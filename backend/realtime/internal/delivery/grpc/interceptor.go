// interceptor.go provides unary gRPC recovery, request-id, logging, metrics and auth interceptors.
package grpcdelivery

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"
	"time"

	"github.com/NgMinPhuc/QuizBattle/backend/realtime/internal/domain"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// Incoming gRPC metadata keys carrying caller credentials and request correlation ID.
const (
	metaAppID     = "x-app-id"
	metaAppKey    = "x-app-key"
	metaRequestID = "x-request-id"
)

// High-volume RPCs logged at DEBUG when OK to avoid flooding INFO logs during live matches.
var highVolumeMethods = map[string]bool{
	"/realtime.v1.RealtimeGatewayService/Publish":      true,
	"/realtime.v1.RealtimeGatewayService/PublishBatch": true,
	"/realtime.v1.RealtimeGatewayService/GetPresence":  true,
}

type appContextKey struct{}
type requestIDContextKey struct{}

// Authenticator validates caller app credentials.
type Authenticator interface {
	Authenticate(appID, appKey string) (*domain.App, error)
}

// GRPCMetrics records gRPC request counts and durations.
type GRPCMetrics interface {
	ObserveGRPC(method, statusCode string, dur time.Duration)
}

// RecoveryInterceptor catches panics in handlers, logs them, and returns codes.Internal.
func RecoveryInterceptor(logger *slog.Logger) grpc.UnaryServerInterceptor {
	if logger == nil {
		logger = slog.Default()
	}
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		defer func() {
			if r := recover(); r != nil {
				logger.ErrorContext(ctx, "grpc handler panicked",
					slog.String("method", info.FullMethod),
					slog.String("request_id", RequestIDFromContext(ctx)),
					slog.String("panic", fmt.Sprint(r)),
				)
				err = status.Error(codes.Internal, "internal gateway error")
			}
		}()
		return handler(ctx, req)
	}
}

// RequestIDInterceptor extracts x-request-id from metadata (or generates one) and stores it in ctx.
func RequestIDInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, _ *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		reqID := ""
		if md, ok := metadata.FromIncomingContext(ctx); ok {
			if vals := md.Get(metaRequestID); len(vals) > 0 && vals[0] != "" {
				reqID = vals[0]
			}
		}
		if reqID == "" {
			var b [8]byte
			_, _ = rand.Read(b[:])
			reqID = hex.EncodeToString(b[:])
		}
		return handler(context.WithValue(ctx, requestIDContextKey{}, reqID), req)
	}
}

// AuthInterceptor validates x-app-id and x-app-key metadata and stores the caller's App in ctx.
func AuthInterceptor(auth Authenticator) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, _ *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return nil, mapError(domain.ErrUnauthenticated)
		}
		ids := md.Get(metaAppID)
		keys := md.Get(metaAppKey)
		if len(ids) == 0 || len(keys) == 0 {
			return nil, mapError(domain.ErrUnauthenticated)
		}
		caller, err := auth.Authenticate(ids[0], keys[0])
		if err != nil {
			return nil, mapError(err)
		}
		return handler(context.WithValue(ctx, appContextKey{}, caller), req)
	}
}

// LoggingInterceptor logs every gRPC call with method, status, duration and request_id,
// and records metrics when obs is non-nil. It never logs tokens, keys or message payloads.
func LoggingInterceptor(logger *slog.Logger, obs GRPCMetrics) grpc.UnaryServerInterceptor {
	if logger == nil {
		logger = slog.Default()
	}
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		start := time.Now()
		resp, err := handler(ctx, req)
		dur := time.Since(start)
		code := status.Code(err)

		if obs != nil {
			obs.ObserveGRPC(info.FullMethod, code.String(), dur)
		}

		attrs := []slog.Attr{
			slog.String("method", info.FullMethod),
			slog.String("status", code.String()),
			slog.Int64("duration_ms", dur.Milliseconds()),
			slog.String("request_id", RequestIDFromContext(ctx)),
		}
		level := slog.LevelInfo
		if code != codes.OK {
			level = slog.LevelWarn
		} else if highVolumeMethods[info.FullMethod] {
			level = slog.LevelDebug
		}
		logger.LogAttrs(ctx, level, "grpc request", attrs...)
		return resp, err
	}
}

// RequestIDFromContext returns the request_id attached by RequestIDInterceptor, if any.
func RequestIDFromContext(ctx context.Context) string {
	id, _ := ctx.Value(requestIDContextKey{}).(string)
	return id
}

// appFromContext extracts the authenticated *domain.App stored by AuthInterceptor.
func appFromContext(ctx context.Context) *domain.App {
	caller, _ := ctx.Value(appContextKey{}).(*domain.App)
	return caller
}
