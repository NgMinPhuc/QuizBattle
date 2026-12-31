//go:build demo

// Temporary HTTP bridge for manual testing of the realtime gateway before game-api exists.
// Remove once game-api issues realtime tokens (plan 010).
package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	realtimev1 "github.com/NgMinPhuc/QuizBattle/backend/api/gen/realtime/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const (
	defaultDemoHTTPAddr = "127.0.0.1:8090"
	defaultGatewayAddr  = "127.0.0.1:9090"
	defaultAppID        = "quiz"
	rpcTimeout          = 5 * time.Second
	maxBodyBytes        = 64 * 1024
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("realtime-demo exited with error", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	gatewayAddr := envOr("GATEWAY_GRPC_ADDR", defaultGatewayAddr)
	httpAddr := envOr("DEMO_HTTP_ADDR", defaultDemoHTTPAddr)
	appID := envOr("GATEWAY_APP_ID", defaultAppID)
	appKey := strings.TrimSpace(os.Getenv("GATEWAY_APP_KEY"))
	if appKey == "" {
		appKey = strings.TrimSpace(os.Getenv("GATEWAY_APP_KEY_QUIZ"))
	}
	if appKey == "" {
		return errors.New("missing GATEWAY_APP_KEY (or GATEWAY_APP_KEY_QUIZ)")
	}

	conn, err := grpc.NewClient(gatewayAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return fmt.Errorf("dial gateway %s: %w", gatewayAddr, err)
	}
	defer func() { _ = conn.Close() }()

	client := realtimev1.NewRealtimeGatewayServiceClient(conn)
	withAuth := func(ctx context.Context) (context.Context, context.CancelFunc) {
		c, cancel := context.WithTimeout(ctx, rpcTimeout)
		return metadata.NewOutgoingContext(c, metadata.Pairs(
			"x-app-id", appID,
			"x-app-key", appKey,
		)), cancel
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /token", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			UserID  string `json:"user_id"`
			Channel string `json:"channel"`
		}
		if err := decodeJSON(w, r, &req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		ctx, cancel := withAuth(r.Context())
		defer cancel()

		connResp, err := client.IssueConnectionToken(ctx, &realtimev1.IssueConnectionTokenRequest{
			UserId: req.UserID,
		})
		if err != nil {
			writeGRPCError(w, err)
			return
		}

		out := map[string]any{
			"connection_token": connResp.GetToken(),
			"expires_at":       connResp.GetExpiresAt().AsTime().Format(time.RFC3339),
		}
		if req.Channel != "" {
			subResp, err := client.IssueSubscriptionToken(ctx, &realtimev1.IssueSubscriptionTokenRequest{
				UserId:  req.UserID,
				Channel: req.Channel,
			})
			if err != nil {
				writeGRPCError(w, err)
				return
			}
			out["subscription_token"] = subResp.GetToken()
		}
		writeJSON(w, http.StatusOK, out)
	})

	mux.HandleFunc("POST /send", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Channel string          `json:"channel"`
			Type    string          `json:"type"`
			ID      string          `json:"id"`
			Data    json.RawMessage `json:"data"`
		}
		if err := decodeJSON(w, r, &req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		if req.Type == "" {
			req.Type = "demo.message"
		}
		if req.ID == "" {
			req.ID = newID()
		}
		if len(req.Data) == 0 {
			req.Data = json.RawMessage(`{}`)
		}

		ctx, cancel := withAuth(r.Context())
		defer cancel()

		_, err := client.Publish(ctx, &realtimev1.PublishRequest{
			Message: &realtimev1.Message{
				Channel:  req.Channel,
				Type:     req.Type,
				Id:       req.ID,
				SentAt:   timestamppb.Now(),
				DataJson: req.Data,
			},
		})
		if err != nil {
			writeGRPCError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "id": req.ID})
	})

	srv := &http.Server{
		Addr:              httpAddr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		logger.Info("realtime-demo listening", slog.String("addr", httpAddr), slog.String("gateway", gatewayAddr))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	case err := <-errCh:
		return err
	}
}

func envOr(name, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(name)); v != "" {
		return v
	}
	return fallback
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("invalid JSON body: %w", err)
	}
	return nil
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeGRPCError(w http.ResponseWriter, err error) {
	st := status.Convert(err)
	writeJSON(w, http.StatusBadGateway, map[string]string{
		"code":    st.Code().String(),
		"message": st.Message(),
	})
}

func newID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b[:])
}
