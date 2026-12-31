// Package token signs HS256 JWTs for Centrifugo connections and channel subscriptions.
// Architectural role: infra adapter implementing usecase.TokenSigner.
package token

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// TTL is how long connection and subscription tokens stay valid.
const TTL = 15 * time.Minute

// Issuer signs HS256 JWTs using separate secrets for connection and subscription tokens.
// Separating secrets prevents a connection token from being replayed as a subscription token.
type Issuer struct {
	connSecret []byte           // HMAC key for connection JWTs
	subSecret  []byte           // separate HMAC key for channel subscription JWTs
	now        func() time.Time // clock injection for deterministic unit tests
}

// NewIssuer creates an issuer using separate secrets for connection and subscription tokens.
func NewIssuer(connSecret, subSecret string, now func() time.Time) (*Issuer, error) {
	// Refuse to create an issuer with empty signing keys.
	if connSecret == "" {
		return nil, errors.New("connection token secret is empty")
	}
	if subSecret == "" {
		return nil, errors.New("subscription token secret is empty")
	}
	// Default to wall-clock time when callers do not inject a test clock.
	if now == nil {
		now = time.Now
	}
	return &Issuer{
		connSecret: []byte(connSecret),
		subSecret:  []byte(subSecret),
		now:        now,
	}, nil
}

// ConnectionToken signs a connection token for userID.
func (i *Issuer) ConnectionToken(userID string) (string, time.Time, error) {
	// Require userID so Centrifugo can bind the WebSocket session to a known user.
	if userID == "" {
		return "", time.Time{}, errors.New("user_id is empty")
	}
	// Truncate to whole seconds so the returned expiresAt matches JWT exp (NumericDate precision).
	issuedAt := i.now().UTC().Truncate(time.Second)
	expiresAt := issuedAt.Add(TTL)

	// Build standard JWT claims with sub=userID and a short 15-minute lifetime.
	claims := jwt.RegisteredClaims{
		Subject:   userID,
		IssuedAt:  jwt.NewNumericDate(issuedAt),
		ExpiresAt: jwt.NewNumericDate(expiresAt),
	}
	// Sign with HS256 using connSecret (separate from subSecret to prevent token swapping).
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(i.connSecret)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("sign connection token: %w", err)
	}
	return signed, expiresAt, nil
}

// subscriptionClaims extends standard JWT claims with the target Centrifugo channel.
type subscriptionClaims struct {
	jwt.RegisteredClaims
	Channel string `json:"channel"`
}

// SubscriptionToken signs a channel subscription token for userID.
func (i *Issuer) SubscriptionToken(userID, channel string) (string, time.Time, error) {
	// Require both userID and channel before signing so the token is scoped to one user and channel.
	if userID == "" {
		return "", time.Time{}, errors.New("user_id is empty")
	}
	if channel == "" {
		return "", time.Time{}, errors.New("channel is empty")
	}
	// Truncate to whole seconds so the returned expiresAt matches JWT exp (NumericDate precision).
	issuedAt := i.now().UTC().Truncate(time.Second)
	expiresAt := issuedAt.Add(TTL)

	// Bind sub and channel in the claims so Centrifugo restricts this token to one exact channel.
	claims := subscriptionClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(issuedAt),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
		Channel: channel,
	}
	// Sign with HS256 using the dedicated subSecret (separate from connSecret).
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(i.subSecret)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("sign subscription token: %w", err)
	}
	return signed, expiresAt, nil
}
