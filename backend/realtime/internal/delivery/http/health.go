// Package httpdelivery exposes the gateway's HTTP endpoints: /healthz, /metrics and /publish proxy.
// Architectural role: delivery layer for liveness probes, Prometheus scraping and Centrifugo publish proxy.
package httpdelivery

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/NgMinPhuc/QuizBattle/backend/realtime/internal/domain"
)

const (
	// Cap proxy request body size to prevent oversized chat payloads from consuming memory.
	maxPublishBodyBytes = 16 * 1024

	// Centrifugo proxy error codes returned inside HTTP 200 responses.
	centrifugoErrInternal         = 100
	centrifugoErrPermissionDenied = 103
	centrifugoErrBadRequest       = 108
	centrifugoErrLimitExceeded    = 111
)

// ClientPublisher validates and wraps browser-published chat messages.
type ClientPublisher interface {
	HandleClientPublish(ctx context.Context, userID, channel string, rawData json.RawMessage) (json.RawMessage, error)
}

type publishProxyRequest struct {
	User    string          `json:"user"`
	Channel string          `json:"channel"`
	Data    json.RawMessage `json:"data"`
}

type publishProxyResponse struct {
	Result *publishProxyResult `json:"result,omitempty"`
	Error  *publishProxyError  `json:"error,omitempty"`
}

type publishProxyResult struct {
	Data json.RawMessage `json:"data"`
}

type publishProxyError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// NewHandler returns the HTTP handler for /healthz, /metrics (optional), and /publish (optional).
func NewHandler(publisher ClientPublisher, metricsHandler http.Handler) http.Handler {
	mux := http.NewServeMux()

	// Liveness check for Docker/orchestrator probes; intentionally bypasses auth and dependencies.
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok\n"))
	})

	if metricsHandler != nil {
		mux.Handle("GET /metrics", metricsHandler)
	}

	if publisher != nil {
		mux.HandleFunc("POST /publish", handlePublishProxy(publisher))
	}

	return mux
}

func handlePublishProxy(publisher ClientPublisher) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, maxPublishBodyBytes)
		defer func() { _ = r.Body.Close() }()

		var req publishProxyRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeProxyError(w, centrifugoErrBadRequest, "bad request")
			return
		}

		envelope, err := publisher.HandleClientPublish(r.Context(), req.User, req.Channel, req.Data)
		if err != nil {
			code, msg := mapProxyError(err)
			writeProxyError(w, code, msg)
			return
		}

		writeProxyJSON(w, publishProxyResponse{
			Result: &publishProxyResult{Data: envelope},
		})
	}
}

func mapProxyError(err error) (int, string) {
	switch {
	case errors.Is(err, domain.ErrPermissionDenied), errors.Is(err, domain.ErrChannelNotAllowed):
		return centrifugoErrPermissionDenied, "permission denied"
	case errors.Is(err, domain.ErrRateLimited):
		return centrifugoErrLimitExceeded, "rate limit exceeded"
	case errors.Is(err, domain.ErrInvalidArgument):
		return centrifugoErrBadRequest, "invalid message"
	default:
		return centrifugoErrInternal, "internal error"
	}
}

func writeProxyError(w http.ResponseWriter, code int, message string) {
	writeProxyJSON(w, publishProxyResponse{
		Error: &publishProxyError{Code: code, Message: message},
	})
}

func writeProxyJSON(w http.ResponseWriter, payload publishProxyResponse) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(payload)
}
