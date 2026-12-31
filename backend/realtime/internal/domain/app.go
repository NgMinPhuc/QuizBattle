// app.go defines caller identity, API key verification and channel ACLs.
package domain

import (
	"crypto/sha256"
	"crypto/subtle"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	// A pattern has a namespace, a fixed name and one {id} at the end: "quiz:room.{id}".
	patternRx = regexp.MustCompile(`^([a-z0-9_-]+:[a-z0-9_-]+\.)\{id\}$`)
	// Restrict channel IDs to safe characters to prevent wildcard or separator injection.
	idRx = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
)

// RateLimit bounds how many messages a user may publish within Window.
// Zero Count disables rate limiting.
type RateLimit struct {
	Count  int
	Window time.Duration
}

// Enabled reports whether a positive rate limit is configured.
func (r RateLimit) Enabled() bool {
	return r.Count > 0 && r.Window > 0
}

// ParseRateLimit parses specs like "5/s", "30/m", or "100/h". Empty string disables limiting.
func ParseRateLimit(spec string) (RateLimit, error) {
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return RateLimit{}, nil
	}
	countStr, unit, ok := strings.Cut(spec, "/")
	if !ok {
		return RateLimit{}, fmt.Errorf("rate_limit %q must look like <count>/<s|m|h>", spec)
	}
	count, err := strconv.Atoi(strings.TrimSpace(countStr))
	if err != nil || count <= 0 {
		return RateLimit{}, fmt.Errorf("rate_limit %q must have a positive count", spec)
	}
	var window time.Duration
	switch strings.TrimSpace(unit) {
	case "s":
		window = time.Second
	case "m":
		window = time.Minute
	case "h":
		window = time.Hour
	default:
		return RateLimit{}, fmt.Errorf("rate_limit %q unit must be s, m, or h", spec)
	}
	return RateLimit{Count: count, Window: window}, nil
}

// App is one caller of the gateway and the channels it may touch.
type App struct {
	ID            string
	ClientPublish bool
	RateLimit     RateLimit
	keyHash       [sha256.Size]byte // SHA-256 digest of the app key; raw key is never stored
	prefixes      []string          // channel patterns without {id}, such as "quiz:room."
}

// ParseChannelPrefix validates a pattern like "quiz:room.{id}" and returns "quiz:room.".
func ParseChannelPrefix(pattern string) (string, error) {
	// Capture the static "namespace:name." prefix and reject patterns without a trailing "{id}".
	match := patternRx.FindStringSubmatch(pattern)
	if match == nil {
		return "", fmt.Errorf("channel %q must look like namespace:name.{id}", pattern)
	}
	return match[1], nil
}

// ChannelPattern strips the dynamic {id} suffix from a channel for safe low-cardinality metric labels.
// Example: "quiz:room.0194f3a2" -> "quiz:room".
func ChannelPattern(channel string) string {
	prefix, _, ok := strings.Cut(channel, ".")
	if !ok || prefix == "" {
		return "unknown"
	}
	return prefix
}

// NewApp creates an App with a hashed key and validated channel prefixes.
func NewApp(id, key string, prefixes []string) *App {
	return NewAppWithOptions(id, key, prefixes, false, RateLimit{})
}

// NewAppWithOptions creates an App with client publish and rate limit settings.
func NewAppWithOptions(id, key string, prefixes []string, clientPublish bool, rateLimit RateLimit) *App {
	// Defensively copy prefixes so callers cannot mutate ACLs after construction.
	copied := make([]string, len(prefixes))
	copy(copied, prefixes)
	// Store only the SHA-256 digest of the key so plaintext secrets are not kept in memory.
	return &App{
		ID:            id,
		ClientPublish: clientPublish,
		RateLimit:     rateLimit,
		keyHash:       sha256.Sum256([]byte(key)),
		prefixes:      copied,
	}
}

// VerifyKey checks key in constant time without leaking key length or bytes.
func (a *App) VerifyKey(key string) bool {
	// Hashing first normalizes input length before ConstantTimeCompare to avoid timing leaks.
	got := sha256.Sum256([]byte(key))
	return subtle.ConstantTimeCompare(got[:], a.keyHash[:]) == 1
}

// Allows reports whether the app may touch this exact channel.
func (a *App) Allows(channel string) bool {
	// Match a configured prefix and ensure the trailing {id} segment has no extra delimiters.
	for _, prefix := range a.prefixes {
		if id, ok := strings.CutPrefix(channel, prefix); ok {
			return idRx.MatchString(id)
		}
	}
	return false
}
