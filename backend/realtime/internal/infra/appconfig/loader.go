// Package appconfig loads the gateway's app registry from a YAML file.
// Architectural role: infra adapter implementing usecase.AppRegistry.
package appconfig

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/NgMinPhuc/QuizBattle/backend/realtime/internal/domain"
	"go.yaml.in/yaml/v3"
)

// Registry holds every app declared in the YAML file. It never changes after Load.
type Registry struct {
	byID   map[string]*domain.App
	byList []*domain.App
}

// appsFile mirrors the YAML schema in infra/gateway/apps.yml.
type appsFile struct {
	Apps map[string]struct {
		KeyEnv        string   `yaml:"key_env"`        // env var name holding the app's secret key
		Channels      []string `yaml:"channels"`       // allowed channel patterns, e.g. "quiz:room.{id}"
		ClientPublish bool     `yaml:"client_publish"` // whether browsers may publish via /publish proxy
		RateLimit     string   `yaml:"rate_limit"`     // optional client publish limit, e.g. "5/s"
	} `yaml:"apps"`
}

// Load reads the apps file and takes each app's key from the variable it names.
// Any mistake is an error, so the gateway refuses to start with a broken file.
func Load(path string, getenv func(string) string) (*Registry, error) {
	// Read the raw YAML file from disk.
	raw, err := os.ReadFile(path) // #nosec G304 -- the path comes from our own configuration
	if err != nil {
		return nil, fmt.Errorf("read apps file: %w", err)
	}
	// Reject unknown YAML fields so typos in apps.yml fail fast instead of being ignored.
	var file appsFile
	decoder := yaml.NewDecoder(bytes.NewReader(raw))
	decoder.KnownFields(true)
	if err := decoder.Decode(&file); err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	// Refuse to start with an empty registry; at least one calling app must be configured.
	if len(file.Apps) == 0 {
		return nil, fmt.Errorf("%s declares no apps", path)
	}

	// Track channel prefix ownership across apps so no two apps can claim the same namespace.
	reg := &Registry{
		byID:   make(map[string]*domain.App, len(file.Apps)),
		byList: make([]*domain.App, 0, len(file.Apps)),
	}
	owners := map[string]string{} // channel prefix -> app id
	for id, declared := range file.Apps {
		// Validate app id and resolve its secret key from the named environment variable.
		if id == "" {
			return nil, fmt.Errorf("%s has an app with an empty id", path)
		}
		if declared.KeyEnv == "" {
			return nil, fmt.Errorf("app %q has no key_env", id)
		}
		key := getenv(declared.KeyEnv)
		if key == "" {
			return nil, fmt.Errorf("app %q: variable %s is empty", id, declared.KeyEnv)
		}
		if len(declared.Channels) == 0 {
			return nil, fmt.Errorf("app %q has no channels", id)
		}
		rateLimit, err := domain.ParseRateLimit(declared.RateLimit)
		if err != nil {
			return nil, fmt.Errorf("app %q: %w", id, err)
		}

		// Parse each channel pattern into a static prefix and verify no overlap across apps.
		prefixes := make([]string, 0, len(declared.Channels))
		for _, pattern := range declared.Channels {
			prefix, err := domain.ParseChannelPrefix(pattern)
			if err != nil {
				return nil, fmt.Errorf("app %q: %w", id, err)
			}
			if owner, taken := owners[prefix]; taken {
				return nil, fmt.Errorf("channel %q is declared by both %q and %q", pattern, owner, id)
			}
			owners[prefix] = id
			prefixes = append(prefixes, prefix)
		}
		// Build the immutable domain.App (which hashes the key) and register it by ID.
		app := domain.NewAppWithOptions(id, key, prefixes, declared.ClientPublish, rateLimit)
		reg.byID[id] = app
		reg.byList = append(reg.byList, app)
	}
	return reg, nil
}

// Authenticate returns the app when the key is right. It does not say whether the id or the
// key was wrong.
func (r *Registry) Authenticate(id, key string) (*domain.App, bool) {
	// Look up by ID, then verify the key in constant time; return the same failure for both.
	a, ok := r.byID[id]
	if !ok || !a.VerifyKey(key) {
		return nil, false
	}
	return a, true
}

// FindByChannel returns the app that owns channel, if any.
func (r *Registry) FindByChannel(channel string) (*domain.App, bool) {
	for _, a := range r.byList {
		if a.Allows(channel) {
			return a, true
		}
	}
	return nil, false
}
