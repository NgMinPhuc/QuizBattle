// Package usecase implements the realtime gateway application use cases.
// Architectural role: usecase layer. Ports here invert dependencies on infra adapters.
package usecase

import (
	"context"
	"encoding/json"
	"time"

	"github.com/NgMinPhuc/QuizBattle/backend/realtime/internal/domain"
)

// AppRegistry looks up and authenticates calling apps and resolves channel owners.
type AppRegistry interface {
	Authenticate(id, key string) (*domain.App, bool)
	FindByChannel(channel string) (*domain.App, bool)
}

// TokenSigner signs Centrifugo connection and subscription tokens.
type TokenSigner interface {
	ConnectionToken(userID string) (string, time.Time, error)
	SubscriptionToken(userID, channel string) (string, time.Time, error)
}

// Broker talks to the realtime broker (Centrifugo) for publishing, presence and unsubscribing.
type Broker interface {
	Publish(ctx context.Context, channel, id string, payload json.RawMessage) error
	Presence(ctx context.Context, channel string) ([]string, error)
	Unsubscribe(ctx context.Context, userID, channel string) error
}

// PermissionStore persists per-channel chat publish rights and rate-limit counters.
type PermissionStore interface {
	SavePublishRight(ctx context.Context, channel, userID string, right domain.PublishRight, ttl time.Duration) error
	GetPublishRight(ctx context.Context, channel, userID string) (domain.PublishRight, bool, error)
	SetCanPublish(ctx context.Context, channel string, userIDs []string, canPublish bool) error
	AllowRate(ctx context.Context, channel, userID string, limit int, window time.Duration) (bool, error)
}

// Metrics records low-cardinality publish and chat moderation measurements.
type Metrics interface {
	ObservePublish(channelPattern string, okResult bool, dur time.Duration)
	IncChatBlocked(reason string)
}
