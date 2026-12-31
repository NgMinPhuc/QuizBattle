// Package redisstore stores chat publish permissions and rate limits in Redis (standalone or Sentinel).
// Architectural role: infra adapter implementing usecase.PermissionStore and usecase.RateLimiter.
package redisstore

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/NgMinPhuc/QuizBattle/backend/realtime/internal/domain"
)

const (
	defaultOpTimeout = 2 * time.Second
	maxIdleConns     = 16
	maxRESPBulkBytes = 1024 * 1024 // 1 MiB cap on a single Redis bulk string response
	maxRESPArrayLen  = 1024        // cap on Redis array length to bound allocations
)

// Config configures a Redis client in either standalone (Addr) or Sentinel mode.
type Config struct {
	Addr          string        // standalone Redis host:port (used when SentinelAddrs is empty)
	SentinelAddrs []string      // Sentinel host:port list for automatic master discovery
	MasterName    string        // Sentinel master name, e.g. "quizbattle"
	Password      string        // Redis AUTH password (optional if empty)
	OpTimeout     time.Duration // per-operation timeout fallback when ctx has no deadline
}

// Store is a minimal RESP2 Redis client with pooling and Sentinel master discovery.
type Store struct {
	cfg       Config
	opTimeout time.Duration

	mu         sync.Mutex
	masterAddr string
	pool       []net.Conn
	closed     bool
}

// New creates a Store from cfg without opening connections eagerly.
func New(cfg Config) (*Store, error) {
	cfg.Addr = strings.TrimSpace(cfg.Addr)
	cfg.MasterName = strings.TrimSpace(cfg.MasterName)
	var sentinels []string
	for _, a := range cfg.SentinelAddrs {
		if s := strings.TrimSpace(a); s != "" {
			sentinels = append(sentinels, s)
		}
	}
	cfg.SentinelAddrs = sentinels

	if len(cfg.SentinelAddrs) > 0 {
		if cfg.MasterName == "" {
			return nil, errors.New("redis sentinel master name is required")
		}
	} else if cfg.Addr == "" {
		return nil, errors.New("either redis addr or sentinel addrs is required")
	}

	timeout := cfg.OpTimeout
	if timeout <= 0 {
		timeout = defaultOpTimeout
	}
	return &Store{
		cfg:        cfg,
		opTimeout:  timeout,
		masterAddr: cfg.Addr,
	}, nil
}

// Close closes all idle pooled connections.
func (s *Store) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	for _, c := range s.pool {
		_ = c.Close()
	}
	s.pool = nil
	return nil
}

func permKey(channel, userID string) string {
	return "gw:perm:" + channel + ":" + userID
}

func rateKey(channel, userID string) string {
	return "gw:rl:" + channel + ":" + userID
}

// SavePublishRight stores a user's publish permission and display name for channel with ttl.
func (s *Store) SavePublishRight(ctx context.Context, channel, userID string, right domain.PublishRight, ttl time.Duration) error {
	if ttl <= 0 {
		return errors.New("ttl must be positive")
	}
	raw, err := json.Marshal(right)
	if err != nil {
		return fmt.Errorf("marshal publish right: %w", err)
	}
	_, err = s.do(ctx, "SET", permKey(channel, userID), string(raw), "PX", strconv.FormatInt(ttl.Milliseconds(), 10))
	return err
}

// GetPublishRight retrieves a user's publish permission for channel.
// Returns (zero, false, nil) when no permission is stored or it has expired.
func (s *Store) GetPublishRight(ctx context.Context, channel, userID string) (domain.PublishRight, bool, error) {
	val, err := s.do(ctx, "GET", permKey(channel, userID))
	if err != nil {
		return domain.PublishRight{}, false, err
	}
	if val.isNil {
		return domain.PublishRight{}, false, nil
	}
	var right domain.PublishRight
	if err := json.Unmarshal([]byte(val.str), &right); err != nil {
		return domain.PublishRight{}, false, fmt.Errorf("decode publish right: %w", err)
	}
	return right, true, nil
}

// updateCanPublishScript flips can_publish while preserving display_name and remaining PTTL.
// Keys that do not exist are skipped without error.
const updateCanPublishScript = `
local raw = redis.call('GET', KEYS[1])
if not raw then return 0 end
local pttl = redis.call('PTTL', KEYS[1])
if pttl <= 0 then return 0 end
local obj = cjson.decode(raw)
obj['can_publish'] = (ARGV[1] == '1')
redis.call('SET', KEYS[1], cjson.encode(obj), 'PX', pttl)
return 1
`

// SetCanPublish updates can_publish for every listed user who already has a stored permission.
func (s *Store) SetCanPublish(ctx context.Context, channel string, userIDs []string, canPublish bool) error {
	flag := "0"
	if canPublish {
		flag = "1"
	}
	for _, userID := range userIDs {
		if userID == "" {
			continue
		}
		if _, err := s.do(ctx, "EVAL", updateCanPublishScript, "1", permKey(channel, userID), flag); err != nil {
			return err
		}
	}
	return nil
}

// rateLimitScript atomically increments a fixed-window counter and sets expiry on first hit.
const rateLimitScript = `
local count = redis.call('INCR', KEYS[1])
if count == 1 then
  redis.call('PEXPIRE', KEYS[1], ARGV[1])
end
return count
`

// AllowRate checks whether userID is within limit messages per window on channel.
func (s *Store) AllowRate(ctx context.Context, channel, userID string, limit int, window time.Duration) (bool, error) {
	if limit <= 0 || window <= 0 {
		return true, nil
	}
	val, err := s.do(ctx, "EVAL", rateLimitScript, "1", rateKey(channel, userID), strconv.FormatInt(window.Milliseconds(), 10))
	if err != nil {
		return false, err
	}
	return val.integer <= int64(limit), nil
}

// do runs one Redis command, retrying once with a fresh connection / Sentinel lookup on failure.
func (s *Store) do(ctx context.Context, args ...string) (respValue, error) {
	opCtx, cancel := s.withTimeout(ctx)
	defer cancel()

	for attempt := 0; attempt < 2; attempt++ {
		if err := opCtx.Err(); err != nil {
			return respValue{}, err
		}
		conn, err := s.acquireConn(opCtx)
		if err != nil {
			if len(s.cfg.SentinelAddrs) > 0 && attempt == 0 {
				s.invalidateMaster()
				continue
			}
			return respValue{}, err
		}

		val, err := execCommand(opCtx, conn, args...)
		if err != nil {
			_ = conn.Close()
			if attempt == 0 && (isRetryableErr(err) || len(s.cfg.SentinelAddrs) > 0) {
				if isReadOnlyErr(err) || !isRedisAppErr(err) {
					s.invalidateMaster()
					continue
				}
			}
			return respValue{}, err
		}
		s.releaseConn(conn)
		return val, nil
	}
	return respValue{}, errors.New("redis command failed after retry")
}

func (s *Store) withTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	if _, hasDeadline := ctx.Deadline(); hasDeadline {
		return ctx, func() {}
	}
	return context.WithTimeout(ctx, s.opTimeout)
}

func (s *Store) acquireConn(ctx context.Context) (net.Conn, error) {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil, errors.New("redis store is closed")
	}
	if n := len(s.pool); n > 0 {
		conn := s.pool[n-1]
		s.pool = s.pool[:n-1]
		s.mu.Unlock()
		return conn, nil
	}
	addr := s.masterAddr
	s.mu.Unlock()

	if addr == "" {
		discovered, err := s.discoverMaster(ctx)
		if err != nil {
			return nil, err
		}
		addr = discovered
		s.mu.Lock()
		s.masterAddr = addr
		s.mu.Unlock()
	}

	var dialer net.Dialer
	conn, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("dial redis %s: %w", addr, err)
	}
	if s.cfg.Password != "" {
		if _, err := execCommand(ctx, conn, "AUTH", s.cfg.Password); err != nil {
			_ = conn.Close()
			return nil, fmt.Errorf("redis auth: %w", err)
		}
	}
	return conn, nil
}

func (s *Store) releaseConn(conn net.Conn) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || len(s.pool) >= maxIdleConns {
		_ = conn.Close()
		return
	}
	s.pool = append(s.pool, conn)
}

func (s *Store) invalidateMaster() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.cfg.SentinelAddrs) > 0 {
		s.masterAddr = ""
	}
	for _, c := range s.pool {
		_ = c.Close()
	}
	s.pool = nil
}

func (s *Store) discoverMaster(ctx context.Context) (string, error) {
	var lastErr error
	var dialer net.Dialer
	for _, sentinelAddr := range s.cfg.SentinelAddrs {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		conn, err := dialer.DialContext(ctx, "tcp", sentinelAddr)
		if err != nil {
			lastErr = fmt.Errorf("dial sentinel %s: %w", sentinelAddr, err)
			continue
		}
		val, err := execCommand(ctx, conn, "SENTINEL", "get-master-addr-by-name", s.cfg.MasterName)
		_ = conn.Close()
		if err != nil {
			lastErr = fmt.Errorf("sentinel %s query: %w", sentinelAddr, err)
			continue
		}
		if len(val.array) == 2 && val.array[0].str != "" && val.array[1].str != "" {
			return net.JoinHostPort(val.array[0].str, val.array[1].str), nil
		}
		lastErr = fmt.Errorf("sentinel %s returned no master for %s", sentinelAddr, s.cfg.MasterName)
	}
	if lastErr == nil {
		lastErr = errors.New("no sentinel addresses configured")
	}
	return "", lastErr
}

// --- Minimal RESP2 codec ---

type redisError string

func (e redisError) Error() string { return "redis error: " + string(e) }

func isRedisAppErr(err error) bool {
	var re redisError
	return errors.As(err, &re)
}

func isReadOnlyErr(err error) bool {
	var re redisError
	return errors.As(err, &re) && strings.HasPrefix(string(re), "READONLY")
}

func isRetryableErr(err error) bool {
	return !isRedisAppErr(err) || isReadOnlyErr(err)
}

type respValue struct {
	str     string
	integer int64
	array   []respValue
	isNil   bool
}

func execCommand(ctx context.Context, conn net.Conn, args ...string) (respValue, error) {
	if dl, ok := ctx.Deadline(); ok {
		if err := conn.SetDeadline(dl); err != nil {
			return respValue{}, err
		}
	} else {
		if err := conn.SetDeadline(time.Time{}); err != nil {
			return respValue{}, err
		}
	}

	var buf strings.Builder
	fmt.Fprintf(&buf, "*%d\r\n", len(args))
	for _, arg := range args {
		fmt.Fprintf(&buf, "$%d\r\n%s\r\n", len(arg), arg)
	}
	if _, err := io.WriteString(conn, buf.String()); err != nil {
		return respValue{}, err
	}

	return readRESP(bufio.NewReader(conn))
}

func readRESP(r *bufio.Reader) (respValue, error) {
	line, err := readLine(r)
	if err != nil {
		return respValue{}, err
	}
	if len(line) == 0 {
		return respValue{}, errors.New("empty redis response")
	}
	prefix := line[0]
	rest := line[1:]
	switch prefix {
	case '+':
		return respValue{str: rest}, nil
	case '-':
		return respValue{}, redisError(rest)
	case ':':
		n, err := strconv.ParseInt(rest, 10, 64)
		if err != nil {
			return respValue{}, fmt.Errorf("parse redis integer: %w", err)
		}
		return respValue{integer: n}, nil
	case '$':
		n, err := strconv.Atoi(rest)
		if err != nil {
			return respValue{}, fmt.Errorf("parse bulk length: %w", err)
		}
		if n < 0 {
			return respValue{isNil: true}, nil
		}
		if n > maxRESPBulkBytes {
			return respValue{}, fmt.Errorf("redis bulk length %d exceeds limit %d", n, maxRESPBulkBytes)
		}
		data := make([]byte, n+2)
		if _, err := io.ReadFull(r, data); err != nil {
			return respValue{}, err
		}
		return respValue{str: string(data[:n])}, nil
	case '*':
		n, err := strconv.Atoi(rest)
		if err != nil {
			return respValue{}, fmt.Errorf("parse array length: %w", err)
		}
		if n < 0 {
			return respValue{isNil: true}, nil
		}
		if n > maxRESPArrayLen {
			return respValue{}, fmt.Errorf("redis array length %d exceeds limit %d", n, maxRESPArrayLen)
		}
		items := make([]respValue, n)
		for i := 0; i < n; i++ {
			item, err := readRESP(r)
			if err != nil {
				return respValue{}, err
			}
			items[i] = item
		}
		return respValue{array: items}, nil
	default:
		return respValue{}, fmt.Errorf("unexpected redis response prefix %q", prefix)
	}
}

func readLine(r *bufio.Reader) (string, error) {
	line, err := r.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r"), nil
}
