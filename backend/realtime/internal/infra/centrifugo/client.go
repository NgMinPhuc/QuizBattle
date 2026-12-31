// Package centrifugo talks to the Centrifugo Server HTTP API with failover across nodes.
// Architectural role: infra adapter implementing usecase.Broker.
package centrifugo

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"sync/atomic"
	"time"
)

const (
	// DefaultNodeTimeout is the per-node timeout when calling Centrifugo.
	DefaultNodeTimeout = time.Second
	maxSmallRespBytes  = 64 * 1024
	maxPresenceBytes   = 2 * 1024 * 1024
)

// Client calls one or more Centrifugo HTTP API endpoints with automatic failover.
type Client struct {
	urls           []string      // normalized base URLs (no trailing slash)
	apiKey         string        // Centrifugo X-API-Key header value
	perNodeTimeout time.Duration // max wait per node attempt before failing over
	httpClient     *http.Client
	preferred      atomic.Uint64 // index of last healthy node to avoid retrying a dead node first
}

// publishRequest matches Centrifugo's /api/publish JSON payload.
type publishRequest struct {
	Channel        string          `json:"channel"`
	Data           json.RawMessage `json:"data"`
	IdempotencyKey string          `json:"idempotency_key,omitempty"`
}

// presenceRequest matches Centrifugo's /api/presence JSON payload.
type presenceRequest struct {
	Channel string `json:"channel"`
}

// presenceResult decodes the result object of Centrifugo's /api/presence response.
type presenceResult struct {
	Presence map[string]struct {
		User string `json:"user"`
	} `json:"presence"`
}

// unsubscribeRequest matches Centrifugo's /api/unsubscribe JSON payload.
type unsubscribeRequest struct {
	User    string `json:"user"`
	Channel string `json:"channel"`
}

// apiResponse captures Centrifugo's application-level error returned inside HTTP 200 bodies.
type apiResponse struct {
	Result json.RawMessage `json:"result"`
	Error  *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// NewClient creates a client that tries healthy Centrifugo URLs until one succeeds.
func NewClient(urls []string, apiKey string, perNodeTimeout time.Duration) (*Client, error) {
	if len(urls) == 0 {
		return nil, errors.New("centrifugo urls list is empty")
	}
	if apiKey == "" {
		return nil, errors.New("centrifugo api key is empty")
	}
	clean := make([]string, 0, len(urls))
	for _, raw := range urls {
		u := strings.TrimRight(strings.TrimSpace(raw), "/")
		if u == "" {
			return nil, errors.New("centrifugo url is empty")
		}
		clean = append(clean, u)
	}
	if perNodeTimeout <= 0 {
		perNodeTimeout = DefaultNodeTimeout
	}
	return &Client{
		urls:           clean,
		apiKey:         apiKey,
		perNodeTimeout: perNodeTimeout,
		httpClient: &http.Client{
			Transport: &http.Transport{
				MaxIdleConns:        100,
				MaxIdleConnsPerHost: 20,
				IdleConnTimeout:     90 * time.Second,
			},
		},
	}, nil
}

// Publish sends payload to channel with id as the Centrifugo idempotency_key.
// Each URL is tried once, up to perNodeTimeout each, never past ctx's deadline.
func (c *Client) Publish(ctx context.Context, channel, id string, payload json.RawMessage) error {
	body, err := json.Marshal(publishRequest{
		Channel:        channel,
		Data:           payload,
		IdempotencyKey: id,
	})
	if err != nil {
		return fmt.Errorf("marshal publish request: %w", err)
	}
	_, err = c.call(ctx, "/publish", body, maxSmallRespBytes)
	return err
}

// Presence returns distinct user IDs currently subscribed to channel.
// Multiple connections (tabs) of the same user are deduplicated.
func (c *Client) Presence(ctx context.Context, channel string) ([]string, error) {
	body, err := json.Marshal(presenceRequest{Channel: channel})
	if err != nil {
		return nil, fmt.Errorf("marshal presence request: %w", err)
	}
	rawResult, err := c.call(ctx, "/presence", body, maxPresenceBytes)
	if err != nil {
		return nil, err
	}
	if len(rawResult) == 0 {
		return nil, nil
	}
	var parsed presenceResult
	if err := json.Unmarshal(rawResult, &parsed); err != nil {
		return nil, fmt.Errorf("decode presence result: %w", err)
	}
	seen := make(map[string]struct{}, len(parsed.Presence))
	for _, info := range parsed.Presence {
		if info.User != "" {
			seen[info.User] = struct{}{}
		}
	}
	users := make([]string, 0, len(seen))
	for u := range seen {
		users = append(users, u)
	}
	sort.Strings(users)
	return users, nil
}

// Unsubscribe removes userID from channel while keeping their other channels open.
func (c *Client) Unsubscribe(ctx context.Context, userID, channel string) error {
	body, err := json.Marshal(unsubscribeRequest{
		User:    userID,
		Channel: channel,
	})
	if err != nil {
		return fmt.Errorf("marshal unsubscribe request: %w", err)
	}
	_, err = c.call(ctx, "/unsubscribe", body, maxSmallRespBytes)
	return err
}

// call posts body to path across configured nodes starting from the last healthy node.
func (c *Client) call(ctx context.Context, path string, body []byte, maxResp int64) (json.RawMessage, error) {
	n := uint64(len(c.urls))
	startIdx := c.preferred.Load() % n

	var lastErr error
	for offset := uint64(0); offset < n; offset++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		idx := (startIdx + offset) % n
		res, err := c.callOne(ctx, c.urls[idx]+path, body, maxResp)
		if err != nil {
			lastErr = err
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			continue
		}
		if offset > 0 {
			c.preferred.Store(idx)
		}
		return res, nil
	}
	return nil, fmt.Errorf("all centrifugo nodes failed: %w", lastErr)
}

// callOne posts a single JSON request to one Centrifugo node within perNodeTimeout.
func (c *Client) callOne(ctx context.Context, endpoint string, body []byte, maxResp int64) (json.RawMessage, error) {
	attemptCtx, cancel := context.WithTimeout(ctx, c.perNodeTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(attemptCtx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("build centrifugo request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", c.apiKey)

	resp, err := c.httpClient.Do(req) // #nosec G704 -- endpoint comes from our own Centrifugo configuration
	if err != nil {
		return nil, fmt.Errorf("post %s: %w", endpoint, err)
	}
	defer func() {
		// Drain up to 4 KiB so the underlying TCP connection can be reused by http.Transport.
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("centrifugo %s returned HTTP %d", endpoint, resp.StatusCode)
	}

	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxResp))
	if err != nil {
		return nil, fmt.Errorf("read centrifugo response: %w", err)
	}

	// Centrifugo reports API errors inside HTTP 200 JSON bodies, so check parsed.Error too.
	var parsed apiResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, fmt.Errorf("decode centrifugo response: %w", err)
	}
	if parsed.Error != nil {
		return nil, fmt.Errorf("centrifugo error %d: %s", parsed.Error.Code, parsed.Error.Message)
	}
	return parsed.Result, nil
}
