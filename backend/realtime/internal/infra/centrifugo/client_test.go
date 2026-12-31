package centrifugo

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

type publishBody struct {
	Channel        string          `json:"channel"`
	Data           json.RawMessage `json:"data"`
	IdempotencyKey string          `json:"idempotency_key"`
}

func TestNewClientValidation(t *testing.T) {
	if _, err := NewClient(nil, "key", time.Second); err == nil {
		t.Fatal("expected error for empty urls")
	}
	if _, err := NewClient([]string{"http://localhost:8000/api"}, "", time.Second); err == nil {
		t.Fatal("expected error for empty apiKey")
	}
	if _, err := NewClient([]string{"   "}, "key", time.Second); err == nil {
		t.Fatal("expected error for blank url")
	}
}

func TestPublishSuccess(t *testing.T) {
	var gotKey string
	var gotPath string
	var gotBody publishBody

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotKey = r.Header.Get("X-API-Key")
		gotPath = r.URL.Path
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Errorf("decode body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"result":{"offset":1,"epoch":"abc"}}`))
	}))
	defer srv.Close()

	client, err := NewClient([]string{srv.URL + "/api/"}, "secret-api-key", time.Second)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	payload := json.RawMessage(`{"v":1,"app":"quiz","type":"question.opened"}`)
	if err := client.Publish(context.Background(), "quiz:room.1", "msg-1", payload); err != nil {
		t.Fatalf("Publish: %v", err)
	}

	if gotKey != "secret-api-key" {
		t.Fatalf("X-API-Key = %q, want secret-api-key", gotKey)
	}
	if gotPath != "/api/publish" {
		t.Fatalf("path = %q, want /api/publish", gotPath)
	}
	if gotBody.Channel != "quiz:room.1" {
		t.Fatalf("channel = %q, want quiz:room.1", gotBody.Channel)
	}
	if gotBody.IdempotencyKey != "msg-1" {
		t.Fatalf("idempotency_key = %q, want msg-1", gotBody.IdempotencyKey)
	}
	if string(gotBody.Data) != string(payload) {
		t.Fatalf("data = %s, want %s", gotBody.Data, payload)
	}
}

func TestPublishFailover(t *testing.T) {
	tests := []struct {
		name  string
		first func(t *testing.T) (url string, cleanup func())
	}{
		{
			name: "HTTP 200 with error field",
			first: func(t *testing.T) (string, func()) {
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "application/json")
					_, _ = w.Write([]byte(`{"error":{"code":100,"message":"internal error"}}`))
				}))
				return srv.URL + "/api", srv.Close
			},
		},
		{
			name: "HTTP 500",
			first: func(t *testing.T) (string, func()) {
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusInternalServerError)
				}))
				return srv.URL + "/api", srv.Close
			},
		},
		{
			name: "hanging node times out",
			first: func(t *testing.T) (string, func()) {
				release := make(chan struct{})
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					select {
					case <-r.Context().Done():
					case <-release:
					}
				}))
				return srv.URL + "/api", func() {
					close(release)
					srv.Close()
				}
			},
		},
		{
			name: "connection refused",
			first: func(t *testing.T) (string, func()) {
				ln, err := net.Listen("tcp", "127.0.0.1:0")
				if err != nil {
					t.Fatalf("listen: %v", err)
				}
				addr := ln.Addr().String()
				_ = ln.Close()
				return "http://" + addr + "/api", func() {}
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			firstURL, cleanup := tc.first(t)
			defer cleanup()

			var secondID string
			second := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var body publishBody
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Errorf("decode second body: %v", err)
				}
				secondID = body.IdempotencyKey
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"result":{}}`))
			}))
			defer second.Close()

			client, err := NewClient([]string{firstURL, second.URL + "/api"}, "key", 100*time.Millisecond)
			if err != nil {
				t.Fatalf("NewClient: %v", err)
			}

			if err := client.Publish(context.Background(), "quiz:room.1", "same-id-123", json.RawMessage(`{"v":1}`)); err != nil {
				t.Fatalf("Publish failed despite healthy second node: %v", err)
			}
			if secondID != "same-id-123" {
				t.Fatalf("second node got idempotency_key %q, want same-id-123", secondID)
			}
		})
	}
}

func TestPublishAllNodesFail(t *testing.T) {
	var hits atomic.Int32
	failSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer failSrv.Close()

	client, err := NewClient([]string{failSrv.URL + "/api", failSrv.URL + "/api"}, "key", 100*time.Millisecond)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	if err := client.Publish(context.Background(), "quiz:room.1", "msg-1", json.RawMessage(`{}`)); err == nil {
		t.Fatal("expected error when all nodes fail")
	}
	if got := hits.Load(); got != 2 {
		t.Fatalf("hits = %d, want 2 (each URL tried once)", got)
	}
}

func TestPublishCancelledContextStopsImmediately(t *testing.T) {
	var secondHits atomic.Int32
	release := make(chan struct{})
	first := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-release:
		}
	}))
	defer func() {
		close(release)
		first.Close()
	}()

	second := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		secondHits.Add(1)
		_, _ = w.Write([]byte(`{"result":{}}`))
	}))
	defer second.Close()

	client, err := NewClient([]string{first.URL + "/api", second.URL + "/api"}, "key", time.Second)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Millisecond)
	defer cancel()

	start := time.Now()
	err = client.Publish(ctx, "quiz:room.1", "msg-1", json.RawMessage(`{}`))
	elapsed := time.Since(start)

	if err == nil {
		t.Fatal("expected error on cancelled context")
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want DeadlineExceeded", err)
	}
	if secondHits.Load() != 0 {
		t.Fatalf("second node was called %d times after caller deadline", secondHits.Load())
	}
	if elapsed > 500*time.Millisecond {
		t.Fatalf("Publish took %v, expected to stop near caller deadline", elapsed)
	}
}

func TestPresenceDeduplicatesUsers(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/presence" {
			t.Errorf("path = %q, want /api/presence", r.URL.Path)
		}
		var req struct {
			Channel string `json:"channel"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("decode: %v", err)
		}
		if req.Channel != "quiz:room.1" {
			t.Errorf("channel = %q, want quiz:room.1", req.Channel)
		}
		_, _ = w.Write([]byte(`{"result":{"presence":{"c1":{"user":"u2"},"c2":{"user":"u1"},"c3":{"user":"u1"},"c4":{"user":""}}}}`))
	}))
	defer srv.Close()

	client, err := NewClient([]string{srv.URL + "/api"}, "key", time.Second)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	users, err := client.Presence(context.Background(), "quiz:room.1")
	if err != nil {
		t.Fatalf("Presence: %v", err)
	}
	if len(users) != 2 || users[0] != "u1" || users[1] != "u2" {
		t.Fatalf("users = %v, want [u1 u2]", users)
	}
}

func TestUnsubscribeSuccess(t *testing.T) {
	var gotUser, gotChannel string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/unsubscribe" {
			t.Errorf("path = %q, want /api/unsubscribe", r.URL.Path)
		}
		var req struct {
			User    string `json:"user"`
			Channel string `json:"channel"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("decode: %v", err)
		}
		gotUser = req.User
		gotChannel = req.Channel
		_, _ = w.Write([]byte(`{"result":{}}`))
	}))
	defer srv.Close()

	client, err := NewClient([]string{srv.URL + "/api"}, "key", time.Second)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	if err := client.Unsubscribe(context.Background(), "u1", "chat:room.1"); err != nil {
		t.Fatalf("Unsubscribe: %v", err)
	}
	if gotUser != "u1" || gotChannel != "chat:room.1" {
		t.Fatalf("got user=%q channel=%q, want u1 / chat:room.1", gotUser, gotChannel)
	}
}

func TestFailoverRemembersHealthyNode(t *testing.T) {
	var firstHits, secondHits atomic.Int32
	first := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		firstHits.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer first.Close()

	second := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		secondHits.Add(1)
		_, _ = w.Write([]byte(`{"result":{}}`))
	}))
	defer second.Close()

	client, err := NewClient([]string{first.URL + "/api", second.URL + "/api"}, "key", time.Second)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	for i := 0; i < 3; i++ {
		if err := client.Publish(context.Background(), "quiz:room.1", "id", json.RawMessage(`{}`)); err != nil {
			t.Fatalf("Publish %d: %v", i, err)
		}
	}
	if firstHits.Load() != 1 {
		t.Fatalf("firstHits = %d, want 1 (should stay on healthy second node)", firstHits.Load())
	}
	if secondHits.Load() != 3 {
		t.Fatalf("secondHits = %d, want 3", secondHits.Load())
	}
}
