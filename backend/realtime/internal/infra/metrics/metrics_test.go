package metrics

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestCollectorPrometheusOutput(t *testing.T) {
	c := NewCollector()
	c.ObserveGRPC("/realtime.v1.RealtimeGatewayService/Publish", "OK", 15*time.Millisecond)
	c.ObserveGRPC("/realtime.v1.RealtimeGatewayService/Publish", "Unavailable", 200*time.Millisecond)
	c.ObservePublish("quiz:room", true, 8*time.Millisecond)
	c.IncChatBlocked("rate_limited")
	c.IncChatBlocked("permission_denied")

	rec := httptest.NewRecorder()
	c.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	wantSnippets := []string{
		`gateway_grpc_requests_total{method="/realtime.v1.RealtimeGatewayService/Publish",status="OK"} 1`,
		`gateway_grpc_requests_total{method="/realtime.v1.RealtimeGatewayService/Publish",status="Unavailable"} 1`,
		`gateway_grpc_request_duration_seconds_count{method="/realtime.v1.RealtimeGatewayService/Publish"} 2`,
		`gateway_publish_duration_seconds_count{channel_pattern="quiz:room",result="ok"} 1`,
		`gateway_chat_blocked_total{reason="permission_denied"} 1`,
		`gateway_chat_blocked_total{reason="rate_limited"} 1`,
	}
	for _, want := range wantSnippets {
		if !strings.Contains(body, want) {
			t.Errorf("metrics output missing %q\ngot:\n%s", want, body)
		}
	}
}
