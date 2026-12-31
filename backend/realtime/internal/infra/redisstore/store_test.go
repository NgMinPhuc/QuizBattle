package redisstore

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/NgMinPhuc/QuizBattle/backend/realtime/internal/domain"
)

// fakeRedisServer speaks enough RESP2 for SavePublishRight, GetPublishRight, SetCanPublish, AllowRate, and Sentinel.
type fakeRedisServer struct {
	ln       net.Listener
	password string

	mu       sync.Mutex
	kv       map[string]string
	counters map[string]int64
	master   string
}

func startFakeRedis(t *testing.T, password string) *fakeRedisServer {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	s := &fakeRedisServer{
		ln:       ln,
		password: password,
		kv:       make(map[string]string),
		counters: make(map[string]int64),
	}
	go s.serve()
	t.Cleanup(func() { _ = ln.Close() })
	return s
}

func (s *fakeRedisServer) addr() string { return s.ln.Addr().String() }

func (s *fakeRedisServer) serve() {
	for {
		conn, err := s.ln.Accept()
		if err != nil {
			return
		}
		go s.handleConn(conn)
	}
}

func (s *fakeRedisServer) handleConn(conn net.Conn) {
	defer func() { _ = conn.Close() }()
	r := bufio.NewReader(conn)
	authed := s.password == ""

	for {
		cmd, err := readCommand(r)
		if err != nil {
			return
		}
		if len(cmd) == 0 {
			continue
		}
		op := strings.ToUpper(cmd[0])
		if op == "AUTH" {
			if len(cmd) == 2 && cmd[1] == s.password {
				authed = true
				_, _ = io.WriteString(conn, "+OK\r\n")
			} else {
				_, _ = io.WriteString(conn, "-ERR invalid password\r\n")
			}
			continue
		}
		if op == "SENTINEL" && len(cmd) >= 3 && strings.ToUpper(cmd[1]) == "GET-MASTER-ADDR-BY-NAME" {
			host, port, _ := net.SplitHostPort(s.master)
			_, _ = fmt.Fprintf(conn, "*2\r\n$%d\r\n%s\r\n$%d\r\n%s\r\n", len(host), host, len(port), port)
			continue
		}
		if !authed {
			_, _ = io.WriteString(conn, "-NOAUTH Authentication required\r\n")
			continue
		}

		s.mu.Lock()
		switch op {
		case "SET":
			s.kv[cmd[1]] = cmd[2]
			_, _ = io.WriteString(conn, "+OK\r\n")
		case "GET":
			v, ok := s.kv[cmd[1]]
			if !ok {
				_, _ = io.WriteString(conn, "$-1\r\n")
			} else {
				_, _ = fmt.Fprintf(conn, "$%d\r\n%s\r\n", len(v), v)
			}
		case "EVAL":
			script := cmd[1]
			key := cmd[3]
			arg := cmd[4]
			if strings.Contains(script, "can_publish") {
				raw, ok := s.kv[key]
				if !ok {
					_, _ = io.WriteString(conn, ":0\r\n")
				} else {
					var obj domain.PublishRight
					_ = json.Unmarshal([]byte(raw), &obj)
					obj.CanPublish = arg == "1"
					b, _ := json.Marshal(obj)
					s.kv[key] = string(b)
					_, _ = io.WriteString(conn, ":1\r\n")
				}
			} else {
				s.counters[key]++
				_, _ = fmt.Fprintf(conn, ":%d\r\n", s.counters[key])
			}
		default:
			_, _ = io.WriteString(conn, "-ERR unknown command\r\n")
		}
		s.mu.Unlock()
	}
}

func readCommand(r *bufio.Reader) ([]string, error) {
	line, err := readLine(r)
	if err != nil {
		return nil, err
	}
	if !strings.HasPrefix(line, "*") {
		return nil, fmt.Errorf("expected array, got %q", line)
	}
	n, err := strconv.Atoi(line[1:])
	if err != nil {
		return nil, err
	}
	args := make([]string, n)
	for i := 0; i < n; i++ {
		lenLine, err := readLine(r)
		if err != nil {
			return nil, err
		}
		l, err := strconv.Atoi(strings.TrimPrefix(lenLine, "$"))
		if err != nil {
			return nil, err
		}
		buf := make([]byte, l+2)
		if _, err := io.ReadFull(r, buf); err != nil {
			return nil, err
		}
		args[i] = string(buf[:l])
	}
	return args, nil
}

func TestStorePermissionsAndRateLimit(t *testing.T) {
	srv := startFakeRedis(t, "secret-pass")
	store, err := New(Config{Addr: srv.addr(), Password: "secret-pass"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer func() { _ = store.Close() }()

	ctx := context.Background()

	// Missing permission returns found=false.
	if _, found, err := store.GetPublishRight(ctx, "chat:room.1", "u1"); err != nil || found {
		t.Fatalf("GetPublishRight missing = (%v, %v), want (false, nil)", found, err)
	}

	// Save and read back.
	want := domain.PublishRight{CanPublish: true, DisplayName: "An"}
	if err := store.SavePublishRight(ctx, "chat:room.1", "u1", want, 15*time.Minute); err != nil {
		t.Fatalf("SavePublishRight: %v", err)
	}
	got, found, err := store.GetPublishRight(ctx, "chat:room.1", "u1")
	if err != nil || !found || got != want {
		t.Fatalf("GetPublishRight = (%+v, %v, %v), want (%+v, true, nil)", got, found, err, want)
	}

	// SetCanPublish updates existing user and skips unknown user without failing.
	if err := store.SetCanPublish(ctx, "chat:room.1", []string{"u1", "unknown"}, false); err != nil {
		t.Fatalf("SetCanPublish: %v", err)
	}
	got, found, err = store.GetPublishRight(ctx, "chat:room.1", "u1")
	if err != nil || !found || got.CanPublish || got.DisplayName != "An" {
		t.Fatalf("after SetCanPublish = (%+v, %v, %v), want CanPublish=false DisplayName=An", got, found, err)
	}

	// Rate limit allows up to limit and blocks past it.
	for i := 1; i <= 2; i++ {
		ok, err := store.AllowRate(ctx, "chat:room.1", "u1", 2, time.Second)
		if err != nil || !ok {
			t.Fatalf("AllowRate #%d = (%v, %v), want (true, nil)", i, ok, err)
		}
	}
	ok, err := store.AllowRate(ctx, "chat:room.1", "u1", 2, time.Second)
	if err != nil || ok {
		t.Fatalf("AllowRate #3 = (%v, %v), want (false, nil)", ok, err)
	}
}

func TestStoreSentinelDiscovery(t *testing.T) {
	master := startFakeRedis(t, "pass")
	sentinel := startFakeRedis(t, "")
	sentinel.master = master.addr()

	store, err := New(Config{
		SentinelAddrs: []string{sentinel.addr()},
		MasterName:    "quizbattle",
		Password:      "pass",
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer func() { _ = store.Close() }()

	ctx := context.Background()
	want := domain.PublishRight{CanPublish: true, DisplayName: "Binh"}
	if err := store.SavePublishRight(ctx, "chat:room.2", "u2", want, time.Minute); err != nil {
		t.Fatalf("SavePublishRight via sentinel: %v", err)
	}
	got, found, err := store.GetPublishRight(ctx, "chat:room.2", "u2")
	if err != nil || !found || got != want {
		t.Fatalf("GetPublishRight = (%+v, %v, %v), want (%+v, true, nil)", got, found, err, want)
	}
}
