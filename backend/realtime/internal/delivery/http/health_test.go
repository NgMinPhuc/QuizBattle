package httpdelivery

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/NgMinPhuc/QuizBattle/backend/realtime/internal/domain"
	"github.com/NgMinPhuc/QuizBattle/backend/realtime/internal/infra/metrics"
)

type fakeClientPublisher struct {
	resp json.RawMessage
	err  error
}

func (f *fakeClientPublisher) HandleClientPublish(_ context.Context, _, _ string, _ json.RawMessage) (json.RawMessage, error) {
	return f.resp, f.err
}

func TestHealthAndMetricsEndpoints(t *testing.T) {
	collector := metrics.NewCollector()
	collector.IncChatBlocked("rate_limited")
	h := NewHandler(&fakeClientPublisher{}, collector)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusOK || rec.Body.String() != "ok\n" {
		t.Fatalf("/healthz = (%d, %q), want (200, ok\\n)", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `gateway_chat_blocked_total{reason="rate_limited"} 1`) {
		t.Fatalf("/metrics = (%d, %q)", rec.Code, rec.Body.String())
	}
}

func TestPublishProxyResponses(t *testing.T) {
	cases := []struct {
		name     string
		body     string
		pub      *fakeClientPublisher
		wantCode int
		wantData string
	}{
		{
			name:     "allowed",
			body:     `{"user":"u1","channel":"chat:room.1","data":{"text":"hi"}}`,
			pub:      &fakeClientPublisher{resp: json.RawMessage(`{"v":1,"app":"chat","type":"chat.message"}`)},
			wantData: `{"v":1,"app":"chat","type":"chat.message"}`,
		},
		{
			name:     "permission denied",
			body:     `{"user":"u1","channel":"chat:room.1","data":{"text":"hi"}}`,
			pub:      &fakeClientPublisher{err: domain.ErrPermissionDenied},
			wantCode: centrifugoErrPermissionDenied,
		},
		{
			name:     "rate limited",
			body:     `{"user":"u1","channel":"chat:room.1","data":{"text":"hi"}}`,
			pub:      &fakeClientPublisher{err: domain.ErrRateLimited},
			wantCode: centrifugoErrLimitExceeded,
		},
		{
			name:     "invalid argument",
			body:     `{"user":"u1","channel":"chat:room.1","data":{"text":""}}`,
			pub:      &fakeClientPublisher{err: domain.ErrInvalidArgument},
			wantCode: centrifugoErrBadRequest,
		},
		{
			name:     "unavailable",
			body:     `{"user":"u1","channel":"chat:room.1","data":{"text":"hi"}}`,
			pub:      &fakeClientPublisher{err: domain.ErrUnavailable},
			wantCode: centrifugoErrInternal,
		},
		{
			name:     "malformed json",
			body:     `{bad`,
			pub:      &fakeClientPublisher{},
			wantCode: centrifugoErrBadRequest,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := NewHandler(tc.pub, nil)
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/publish", strings.NewReader(tc.body))
			h.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("HTTP status = %d, want 200", rec.Code)
			}
			var parsed publishProxyResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &parsed); err != nil {
				t.Fatalf("decode proxy response: %v", err)
			}
			if tc.wantCode != 0 {
				if parsed.Error == nil || parsed.Error.Code != tc.wantCode {
					t.Fatalf("error = %+v, want code %d", parsed.Error, tc.wantCode)
				}
			} else {
				if parsed.Error != nil || parsed.Result == nil || string(parsed.Result.Data) != tc.wantData {
					t.Fatalf("result = %+v err = %+v, want data %s", parsed.Result, parsed.Error, tc.wantData)
				}
			}
		})
	}
}
