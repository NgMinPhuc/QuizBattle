// Package grpcdelivery exposes the realtime gateway use case over gRPC.
// Architectural role: delivery layer translating protobuf requests and domain errors.
package grpcdelivery

import (
	"context"
	"errors"
	"log/slog"
	"time"

	realtimev1 "github.com/NgMinPhuc/QuizBattle/backend/api/gen/realtime/v1"
	"github.com/NgMinPhuc/QuizBattle/backend/realtime/internal/domain"
	"github.com/NgMinPhuc/QuizBattle/backend/realtime/internal/usecase"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Server adapts gRPC RealtimeGatewayService requests to the Gateway use case.
type Server struct {
	realtimev1.UnimplementedRealtimeGatewayServiceServer
	gw     *usecase.Gateway
	logger *slog.Logger
}

// NewServer creates a gRPC delivery server backed by gw.
func NewServer(gw *usecase.Gateway, logger *slog.Logger) *Server {
	if logger == nil {
		logger = slog.Default()
	}
	return &Server{gw: gw, logger: logger}
}

// NewGRPCServer builds a gRPC server with recovery, request-id, logging/metrics and auth interceptors.
func NewGRPCServer(srv *Server, obs GRPCMetrics) *grpc.Server {
	g := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			RequestIDInterceptor(),
			LoggingInterceptor(srv.logger, obs),
			RecoveryInterceptor(srv.logger),
			AuthInterceptor(srv.gw),
		),
	)
	realtimev1.RegisterRealtimeGatewayServiceServer(g, srv)
	return g
}

// IssueConnectionToken signs a Centrifugo connection token for a user.
func (s *Server) IssueConnectionToken(ctx context.Context, req *realtimev1.IssueConnectionTokenRequest) (*realtimev1.IssueConnectionTokenResponse, error) {
	res, err := s.gw.IssueConnectionToken(appFromContext(ctx), req.GetUserId())
	if err != nil {
		return nil, mapError(err)
	}
	return &realtimev1.IssueConnectionTokenResponse{
		Token:     res.Token,
		ExpiresAt: timestamppb.New(res.ExpiresAt),
	}, nil
}

// IssueSubscriptionToken signs a Centrifugo channel subscription token for a user.
func (s *Server) IssueSubscriptionToken(ctx context.Context, req *realtimev1.IssueSubscriptionTokenRequest) (*realtimev1.IssueSubscriptionTokenResponse, error) {
	res, err := s.gw.IssueSubscriptionToken(
		ctx,
		appFromContext(ctx),
		req.GetUserId(),
		req.GetChannel(),
		req.GetCanPublish(),
		req.GetDisplayName(),
	)
	if err != nil {
		return nil, mapError(err)
	}
	return &realtimev1.IssueSubscriptionTokenResponse{
		Token:     res.Token,
		ExpiresAt: timestamppb.New(res.ExpiresAt),
	}, nil
}

// Publish wraps a message into the standard envelope and publishes it to Centrifugo.
func (s *Server) Publish(ctx context.Context, req *realtimev1.PublishRequest) (*realtimev1.PublishResponse, error) {
	msg := req.GetMessage()
	if msg == nil {
		return nil, status.Error(codes.InvalidArgument, "message is required")
	}
	err := s.gw.Publish(ctx, appFromContext(ctx), toPublishInput(msg))
	if err != nil {
		return nil, mapError(err)
	}
	return &realtimev1.PublishResponse{}, nil
}

// PublishBatch publishes several messages in order and returns per-message status.
func (s *Server) PublishBatch(ctx context.Context, req *realtimev1.PublishBatchRequest) (*realtimev1.PublishBatchResponse, error) {
	msgs := req.GetMessages()
	inputs := make([]usecase.PublishInput, len(msgs))
	for i, msg := range msgs {
		if msg != nil {
			inputs[i] = toPublishInput(msg)
		}
	}
	outcomes, err := s.gw.PublishBatch(ctx, appFromContext(ctx), inputs)
	if err != nil {
		return nil, mapError(err)
	}
	results := make([]*realtimev1.PublishResult, len(outcomes))
	for i, out := range outcomes {
		results[i] = &realtimev1.PublishResult{
			Id:    out.ID,
			Error: mapBatchError(out.Error),
		}
	}
	return &realtimev1.PublishBatchResponse{Results: results}, nil
}

// SetCanPublish updates publish permissions for multiple users in one channel.
func (s *Server) SetCanPublish(ctx context.Context, req *realtimev1.SetCanPublishRequest) (*realtimev1.SetCanPublishResponse, error) {
	if err := s.gw.SetCanPublish(ctx, appFromContext(ctx), req.GetChannel(), req.GetUserIds(), req.GetCanPublish()); err != nil {
		return nil, mapError(err)
	}
	return &realtimev1.SetCanPublishResponse{}, nil
}

// GetPresence returns distinct users currently connected to a channel.
func (s *Server) GetPresence(ctx context.Context, req *realtimev1.GetPresenceRequest) (*realtimev1.GetPresenceResponse, error) {
	users, err := s.gw.GetPresence(ctx, appFromContext(ctx), req.GetChannel())
	if err != nil {
		return nil, mapError(err)
	}
	return &realtimev1.GetPresenceResponse{UserIds: users}, nil
}

// Unsubscribe removes one user from one channel while keeping their other channels open.
func (s *Server) Unsubscribe(ctx context.Context, req *realtimev1.UnsubscribeRequest) (*realtimev1.UnsubscribeResponse, error) {
	if err := s.gw.Unsubscribe(ctx, appFromContext(ctx), req.GetUserId(), req.GetChannel()); err != nil {
		return nil, mapError(err)
	}
	return &realtimev1.UnsubscribeResponse{}, nil
}

func toPublishInput(msg *realtimev1.Message) usecase.PublishInput {
	var sentAt time.Time
	if ts := msg.GetSentAt(); ts != nil && ts.IsValid() {
		sentAt = ts.AsTime()
	}
	return usecase.PublishInput{
		Channel:  msg.GetChannel(),
		Type:     msg.GetType(),
		ID:       msg.GetId(),
		SentAt:   sentAt,
		DataJSON: msg.GetDataJson(),
	}
}

func mapBatchError(code usecase.BatchErrorCode) realtimev1.PublishError {
	switch code {
	case usecase.BatchErrorChannelNotAllowed:
		return realtimev1.PublishError_PUBLISH_ERROR_CHANNEL_NOT_ALLOWED
	case usecase.BatchErrorInvalidMessage:
		return realtimev1.PublishError_PUBLISH_ERROR_INVALID_MESSAGE
	case usecase.BatchErrorUnavailable:
		return realtimev1.PublishError_PUBLISH_ERROR_UNAVAILABLE
	default:
		return realtimev1.PublishError_PUBLISH_ERROR_UNSPECIFIED
	}
}

// mapError is the single boundary mapping domain and context errors to gRPC status codes.
// Internal error details are stripped on auth, unavailable and default paths to avoid leaks.
func mapError(err error) error {
	switch {
	case errors.Is(err, domain.ErrUnauthenticated):
		return status.Error(codes.Unauthenticated, "invalid credentials")
	case errors.Is(err, domain.ErrChannelNotAllowed):
		return status.Error(codes.PermissionDenied, "channel not allowed for app")
	case errors.Is(err, domain.ErrPermissionDenied):
		return status.Error(codes.PermissionDenied, "permission denied")
	case errors.Is(err, domain.ErrRateLimited):
		return status.Error(codes.ResourceExhausted, "rate limit exceeded")
	case errors.Is(err, domain.ErrInvalidArgument):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, domain.ErrUnimplemented):
		return status.Error(codes.Unimplemented, err.Error())
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, "request canceled")
	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, "deadline exceeded")
	case errors.Is(err, domain.ErrUnavailable):
		return status.Error(codes.Unavailable, "realtime dependency unavailable")
	default:
		return status.Error(codes.Internal, "internal gateway error")
	}
}
