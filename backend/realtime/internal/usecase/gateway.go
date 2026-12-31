// gateway.go coordinates app authentication, token signing, broker calls and chat moderation.
package usecase

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/NgMinPhuc/QuizBattle/backend/realtime/internal/domain"
)

// TokenResult holds a signed token and its expiration timestamp.
type TokenResult struct {
	Token     string
	ExpiresAt time.Time
}

// PublishInput is the transport-agnostic input to Publish and PublishBatch.
type PublishInput struct {
	Channel  string
	Type     string
	ID       string
	SentAt   time.Time
	DataJSON []byte
}

// BatchErrorCode classifies per-message failures in PublishBatch.
type BatchErrorCode int

const (
	BatchErrorNone BatchErrorCode = iota
	BatchErrorChannelNotAllowed
	BatchErrorInvalidMessage
	BatchErrorUnavailable
)

// PublishBatchResult reports the outcome of one message in a batch.
type PublishBatchResult struct {
	ID    string
	Error BatchErrorCode
}

type noopMetrics struct{}

func (noopMetrics) ObservePublish(string, bool, time.Duration) {}
func (noopMetrics) IncChatBlocked(string)                      {}

// Gateway orchestrates app authentication, token issuance, broker calls and chat proxy checks.
type Gateway struct {
	apps    AppRegistry
	tokens  TokenSigner
	broker  Broker
	perms   PermissionStore
	metrics Metrics
	logger  *slog.Logger
	now     func() time.Time
	newID   func() string
}

// NewGateway creates a Gateway usecase wired with its ports.
// perms and metrics may be nil when chat moderation or metrics collection is not configured.
func NewGateway(
	apps AppRegistry,
	tokens TokenSigner,
	broker Broker,
	perms PermissionStore,
	metrics Metrics,
	logger *slog.Logger,
) *Gateway {
	if logger == nil {
		logger = slog.Default()
	}
	if metrics == nil {
		metrics = noopMetrics{}
	}
	return &Gateway{
		apps:    apps,
		tokens:  tokens,
		broker:  broker,
		perms:   perms,
		metrics: metrics,
		logger:  logger,
		now:     time.Now,
		newID:   randomID,
	}
}

func randomID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// Authenticate validates app credentials.
func (g *Gateway) Authenticate(appID, appKey string) (*domain.App, error) {
	if appID == "" || appKey == "" {
		return nil, domain.ErrUnauthenticated
	}
	caller, ok := g.apps.Authenticate(appID, appKey)
	if !ok {
		return nil, domain.ErrUnauthenticated
	}
	return caller, nil
}

// IssueConnectionToken issues a connection token for userID.
func (g *Gateway) IssueConnectionToken(caller *domain.App, userID string) (TokenResult, error) {
	if caller == nil {
		return TokenResult{}, domain.ErrUnauthenticated
	}
	if userID == "" {
		return TokenResult{}, fmt.Errorf("%w: user_id is required", domain.ErrInvalidArgument)
	}
	tok, exp, err := g.tokens.ConnectionToken(userID)
	if err != nil {
		return TokenResult{}, fmt.Errorf("issue connection token: %w", err)
	}
	return TokenResult{Token: tok, ExpiresAt: exp}, nil
}

// IssueSubscriptionToken issues a channel subscription token after checking channel ownership.
// For apps with ClientPublish enabled, it also persists can_publish and display_name until expiry.
func (g *Gateway) IssueSubscriptionToken(
	ctx context.Context,
	caller *domain.App,
	userID, channel string,
	canPublish bool,
	displayName string,
) (TokenResult, error) {
	if caller == nil {
		return TokenResult{}, domain.ErrUnauthenticated
	}
	if userID == "" {
		return TokenResult{}, fmt.Errorf("%w: user_id is required", domain.ErrInvalidArgument)
	}
	if channel == "" {
		return TokenResult{}, fmt.Errorf("%w: channel is required", domain.ErrInvalidArgument)
	}
	if !caller.Allows(channel) {
		return TokenResult{}, domain.ErrChannelNotAllowed
	}

	displayName = strings.TrimSpace(displayName)
	if utf8.RuneCountInString(displayName) > domain.MaxDisplayNameLen {
		return TokenResult{}, fmt.Errorf("%w: display_name exceeds %d characters", domain.ErrInvalidArgument, domain.MaxDisplayNameLen)
	}

	tok, exp, err := g.tokens.SubscriptionToken(userID, channel)
	if err != nil {
		return TokenResult{}, fmt.Errorf("issue subscription token: %w", err)
	}

	if caller.ClientPublish {
		if g.perms == nil {
			return TokenResult{}, fmt.Errorf("%w: permission store not configured", domain.ErrUnavailable)
		}
		ttl := time.Until(exp)
		if ttl <= 0 {
			ttl = exp.Sub(g.now())
		}
		if ttl <= 0 {
			ttl = 15 * time.Minute
		}
		right := domain.PublishRight{
			CanPublish:  canPublish,
			DisplayName: displayName,
		}
		if err := g.perms.SavePublishRight(ctx, channel, userID, right, ttl); err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return TokenResult{}, err
			}
			return TokenResult{}, fmt.Errorf("%w: %w", domain.ErrUnavailable, err)
		}
	}

	return TokenResult{Token: tok, ExpiresAt: exp}, nil
}

// Publish validates channel access, wraps the message in the standard envelope and sends it to the broker.
func (g *Gateway) Publish(ctx context.Context, caller *domain.App, in PublishInput) error {
	if caller == nil {
		return domain.ErrUnauthenticated
	}
	if in.Channel == "" {
		return fmt.Errorf("%w: channel is required", domain.ErrInvalidArgument)
	}
	if !caller.Allows(in.Channel) {
		return domain.ErrChannelNotAllowed
	}

	env, err := domain.NewEnvelope(caller.ID, in.Type, in.ID, in.SentAt, in.DataJSON)
	if err != nil {
		return err
	}
	payload, err := json.Marshal(env)
	if err != nil {
		return fmt.Errorf("encode envelope: %w", err)
	}

	start := time.Now()
	err = g.broker.Publish(ctx, in.Channel, in.ID, payload)
	dur := time.Since(start)
	g.metrics.ObservePublish(domain.ChannelPattern(in.Channel), err == nil, dur)

	if err != nil {
		g.logger.WarnContext(ctx, "publish failed",
			slog.String("channel", in.Channel),
			slog.String("message_id", in.ID),
			slog.Int64("duration_ms", dur.Milliseconds()),
		)
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return err
		}
		return fmt.Errorf("%w: %w", domain.ErrUnavailable, err)
	}

	g.logger.DebugContext(ctx, "publish succeeded",
		slog.String("channel", in.Channel),
		slog.String("message_id", in.ID),
		slog.Int64("duration_ms", dur.Milliseconds()),
	)
	return nil
}

// PublishBatch publishes messages in order and reports per-message outcomes without failing the whole batch.
func (g *Gateway) PublishBatch(ctx context.Context, caller *domain.App, inputs []PublishInput) ([]PublishBatchResult, error) {
	if caller == nil {
		return nil, domain.ErrUnauthenticated
	}
	results := make([]PublishBatchResult, len(inputs))
	for i, in := range inputs {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		err := g.Publish(ctx, caller, in)
		res := PublishBatchResult{ID: in.ID, Error: BatchErrorNone}
		if err != nil {
			switch {
			case errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded):
				return nil, err
			case errors.Is(err, domain.ErrChannelNotAllowed):
				res.Error = BatchErrorChannelNotAllowed
			case errors.Is(err, domain.ErrInvalidArgument):
				res.Error = BatchErrorInvalidMessage
			default:
				res.Error = BatchErrorUnavailable
			}
		}
		results[i] = res
	}
	return results, nil
}

// SetCanPublish updates publish permissions for listed users in channel without issuing new tokens.
func (g *Gateway) SetCanPublish(ctx context.Context, caller *domain.App, channel string, userIDs []string, canPublish bool) error {
	if caller == nil {
		return domain.ErrUnauthenticated
	}
	if channel == "" {
		return fmt.Errorf("%w: channel is required", domain.ErrInvalidArgument)
	}
	if !caller.Allows(channel) {
		return domain.ErrChannelNotAllowed
	}
	if len(userIDs) == 0 {
		return nil
	}
	if g.perms == nil {
		return fmt.Errorf("%w: permission store not configured", domain.ErrUnavailable)
	}
	if err := g.perms.SetCanPublish(ctx, channel, userIDs, canPublish); err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return err
		}
		return fmt.Errorf("%w: %w", domain.ErrUnavailable, err)
	}
	return nil
}

// GetPresence returns distinct user IDs currently connected to channel.
func (g *Gateway) GetPresence(ctx context.Context, caller *domain.App, channel string) ([]string, error) {
	if caller == nil {
		return nil, domain.ErrUnauthenticated
	}
	if channel == "" {
		return nil, fmt.Errorf("%w: channel is required", domain.ErrInvalidArgument)
	}
	if !caller.Allows(channel) {
		return nil, domain.ErrChannelNotAllowed
	}
	users, err := g.broker.Presence(ctx, channel)
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return nil, err
		}
		return nil, fmt.Errorf("%w: %w", domain.ErrUnavailable, err)
	}
	return users, nil
}

// Unsubscribe removes one user from one channel while keeping their other channels open.
func (g *Gateway) Unsubscribe(ctx context.Context, caller *domain.App, userID, channel string) error {
	if caller == nil {
		return domain.ErrUnauthenticated
	}
	if userID == "" {
		return fmt.Errorf("%w: user_id is required", domain.ErrInvalidArgument)
	}
	if channel == "" {
		return fmt.Errorf("%w: channel is required", domain.ErrInvalidArgument)
	}
	if !caller.Allows(channel) {
		return domain.ErrChannelNotAllowed
	}
	if err := g.broker.Unsubscribe(ctx, userID, channel); err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return err
		}
		return fmt.Errorf("%w: %w", domain.ErrUnavailable, err)
	}
	return nil
}

// HandleClientPublish validates a Centrifugo publish proxy request, checks permissions and rate limits,
// and returns the JSON-encoded standard envelope with server-attached user_id and display_name.
func (g *Gateway) HandleClientPublish(ctx context.Context, userID, channel string, rawData json.RawMessage) (json.RawMessage, error) {
	if userID == "" || channel == "" {
		g.metrics.IncChatBlocked("invalid_message")
		return nil, fmt.Errorf("%w: user and channel are required", domain.ErrInvalidArgument)
	}

	app, ok := g.apps.FindByChannel(channel)
	if !ok || !app.ClientPublish {
		g.metrics.IncChatBlocked("permission_denied")
		return nil, domain.ErrPermissionDenied
	}

	if g.perms == nil {
		g.metrics.IncChatBlocked("unavailable")
		return nil, fmt.Errorf("%w: permission store not configured", domain.ErrUnavailable)
	}

	// Deny by default if the permission lookup fails or the right is missing/false.
	right, found, err := g.perms.GetPublishRight(ctx, channel, userID)
	if err != nil {
		g.metrics.IncChatBlocked("unavailable")
		return nil, fmt.Errorf("%w: %w", domain.ErrUnavailable, err)
	}
	if !found || !right.CanPublish {
		g.metrics.IncChatBlocked("permission_denied")
		return nil, domain.ErrPermissionDenied
	}

	if app.RateLimit.Enabled() {
		allowed, err := g.perms.AllowRate(ctx, channel, userID, app.RateLimit.Count, app.RateLimit.Window)
		if err != nil {
			g.metrics.IncChatBlocked("unavailable")
			return nil, fmt.Errorf("%w: %w", domain.ErrUnavailable, err)
		}
		if !allowed {
			g.metrics.IncChatBlocked("rate_limited")
			return nil, domain.ErrRateLimited
		}
	}

	text, err := domain.ParseChatText(rawData)
	if err != nil {
		g.metrics.IncChatBlocked("invalid_message")
		return nil, err
	}

	env, err := domain.NewChatEnvelope(app.ID, g.newID(), g.now().UTC(), userID, right.DisplayName, text)
	if err != nil {
		g.metrics.IncChatBlocked("invalid_message")
		return nil, err
	}
	encoded, err := json.Marshal(env)
	if err != nil {
		return nil, fmt.Errorf("encode chat envelope: %w", err)
	}
	return json.RawMessage(encoded), nil
}
