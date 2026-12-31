package token

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestNewIssuerRejectsEmptySecrets(t *testing.T) {
	now := func() time.Time { return time.Unix(1700000000, 0).UTC() }
	if _, err := NewIssuer("", "sub-secret", now); err == nil {
		t.Fatal("expected error when connection secret is empty")
	}
	if _, err := NewIssuer("conn-secret", "", now); err == nil {
		t.Fatal("expected error when subscription secret is empty")
	}
}

func TestConnectionToken(t *testing.T) {
	fixed := time.Unix(1700000000, 0).UTC()
	issuer, err := NewIssuer("conn-secret", "sub-secret", func() time.Time { return fixed })
	if err != nil {
		t.Fatalf("NewIssuer: %v", err)
	}

	raw, expiresAt, err := issuer.ConnectionToken("user-42")
	if err != nil {
		t.Fatalf("ConnectionToken: %v", err)
	}

	wantExp := fixed.Add(TTL)
	if !expiresAt.Equal(wantExp) {
		t.Fatalf("expiresAt = %v, want %v", expiresAt, wantExp)
	}

	claims := jwt.MapClaims{}
	parsed, err := jwt.ParseWithClaims(raw, claims, func(tok *jwt.Token) (any, error) {
		if tok.Method != jwt.SigningMethodHS256 {
			t.Fatalf("alg = %v, want HS256", tok.Method.Alg())
		}
		return []byte("conn-secret"), nil
	}, jwt.WithTimeFunc(func() time.Time { return fixed }))
	if err != nil || !parsed.Valid {
		t.Fatalf("parse with conn secret failed: %v", err)
	}

	if got := claims["sub"]; got != "user-42" {
		t.Fatalf("sub = %v, want user-42", got)
	}
	if got := int64(claims["iat"].(float64)); got != fixed.Unix() {
		t.Fatalf("iat = %d, want %d", got, fixed.Unix())
	}
	if got := int64(claims["exp"].(float64)); got != wantExp.Unix() {
		t.Fatalf("exp = %d, want %d", got, wantExp.Unix())
	}
	if _, hasChannel := claims["channel"]; hasChannel {
		t.Fatal("connection token must not contain channel claim")
	}

	if _, err := jwt.Parse(raw, func(*jwt.Token) (any, error) {
		return []byte("sub-secret"), nil
	}, jwt.WithTimeFunc(func() time.Time { return fixed })); err == nil {
		t.Fatal("connection token verified with subscription secret")
	}
}

func TestSubscriptionToken(t *testing.T) {
	fixed := time.Unix(1700000000, 0).UTC()
	issuer, err := NewIssuer("conn-secret", "sub-secret", func() time.Time { return fixed })
	if err != nil {
		t.Fatalf("NewIssuer: %v", err)
	}

	raw, expiresAt, err := issuer.SubscriptionToken("user-42", "quiz:room.abc")
	if err != nil {
		t.Fatalf("SubscriptionToken: %v", err)
	}

	wantExp := fixed.Add(TTL)
	if !expiresAt.Equal(wantExp) {
		t.Fatalf("expiresAt = %v, want %v", expiresAt, wantExp)
	}

	claims := jwt.MapClaims{}
	parsed, err := jwt.ParseWithClaims(raw, claims, func(tok *jwt.Token) (any, error) {
		if tok.Method != jwt.SigningMethodHS256 {
			t.Fatalf("alg = %v, want HS256", tok.Method.Alg())
		}
		return []byte("sub-secret"), nil
	}, jwt.WithTimeFunc(func() time.Time { return fixed }))
	if err != nil || !parsed.Valid {
		t.Fatalf("parse with sub secret failed: %v", err)
	}

	if got := claims["sub"]; got != "user-42" {
		t.Fatalf("sub = %v, want user-42", got)
	}
	if got := claims["channel"]; got != "quiz:room.abc" {
		t.Fatalf("channel = %v, want quiz:room.abc", got)
	}
	if got := int64(claims["iat"].(float64)); got != fixed.Unix() {
		t.Fatalf("iat = %d, want %d", got, fixed.Unix())
	}
	if got := int64(claims["exp"].(float64)); got != wantExp.Unix() {
		t.Fatalf("exp = %d, want %d", got, wantExp.Unix())
	}

	if _, err := jwt.Parse(raw, func(*jwt.Token) (any, error) {
		return []byte("conn-secret"), nil
	}, jwt.WithTimeFunc(func() time.Time { return fixed })); err == nil {
		t.Fatal("subscription token verified with connection secret")
	}
}

func TestTokenRejectsEmptyInputs(t *testing.T) {
	fixed := time.Unix(1700000000, 0).UTC()
	issuer, err := NewIssuer("conn-secret", "sub-secret", func() time.Time { return fixed })
	if err != nil {
		t.Fatalf("NewIssuer: %v", err)
	}

	if _, _, err := issuer.ConnectionToken(""); err == nil {
		t.Fatal("expected error for empty userID in ConnectionToken")
	}
	if _, _, err := issuer.SubscriptionToken("", "quiz:room.1"); err == nil {
		t.Fatal("expected error for empty userID in SubscriptionToken")
	}
	if _, _, err := issuer.SubscriptionToken("user-1", ""); err == nil {
		t.Fatal("expected error for empty channel in SubscriptionToken")
	}
}
