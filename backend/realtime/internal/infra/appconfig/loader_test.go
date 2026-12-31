package appconfig

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const twoApps = `
apps:
  quiz:
    key_env: KEY_QUIZ
    channels: ["quiz:room.{id}", "quiz:user.{id}", "quizstate:room.{id}"]
  other:
    key_env: KEY_OTHER
    channels: ["other:room.{id}"]
`

func testEnv(name string) string {
	return map[string]string{"KEY_QUIZ": "quiz-secret", "KEY_OTHER": "other-secret"}[name]
}

func load(t *testing.T, yaml string) (*Registry, error) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "apps.yml")
	if err := os.WriteFile(path, []byte(yaml), 0o600); err != nil {
		t.Fatal(err)
	}
	return Load(path, testEnv)
}

func mustLoad(t *testing.T, yaml string) *Registry {
	t.Helper()
	reg, err := load(t, yaml)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	return reg
}

func TestAuthenticate(t *testing.T) {
	reg := mustLoad(t, twoApps)
	tests := map[string]struct {
		id, key string
		want    bool
	}{
		"right key":           {"quiz", "quiz-secret", true},
		"second app":          {"other", "other-secret", true},
		"wrong key":           {"quiz", "nope", false},
		"key prefix":          {"quiz", "quiz-secre", false},
		"another app's key":   {"quiz", "other-secret", false},
		"empty key":           {"quiz", "", false},
		"unknown app":         {"nobody", "quiz-secret", false},
		"unknown app, no key": {"nobody", "", false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			a, ok := reg.Authenticate(tt.id, tt.key)
			if ok != tt.want {
				t.Fatalf("ok = %v, want %v", ok, tt.want)
			}
			if ok && a.ID != tt.id {
				t.Errorf("app = %q, want %q", a.ID, tt.id)
			}
			if !ok && a != nil {
				t.Error("a refused caller got an app")
			}
		})
	}
}

func TestLoadRefusesBadFiles(t *testing.T) {
	entry := func(id, keyEnv, channels string) string {
		return "  " + id + ":\n    key_env: " + keyEnv + "\n    channels: " + channels + "\n"
	}
	quiz := func(channels string) string { return "apps:\n" + entry("quiz", "KEY_QUIZ", channels) }
	room := `["quiz:room.{id}"]`
	tests := map[string]struct{ yaml, want string }{
		"empty file":          {"", "no apps"},
		"no apps":             {"apps: {}", "no apps"},
		"broken YAML":         {"apps: [", "apps.yml"},
		"unknown field":       {quiz(room) + "    chanels: []\n", "chanels"},
		"app declared twice":  {quiz(room) + entry("quiz", "KEY_QUIZ", room), "already defined"},
		"empty app id":        {"apps:\n" + entry(`""`, "KEY_QUIZ", room), "empty id"},
		"no key_env":          {"apps:\n" + entry("quiz", `""`, room), "key_env"},
		"key variable unset":  {"apps:\n" + entry("quiz", "KEY_MISSING", room), "KEY_MISSING"},
		"no channels":         {quiz("[]"), "no channels"},
		"no {id}":             {quiz(`["quiz:room"]`), `"quiz:room"`},
		"no namespace":        {quiz(`["room.{id}"]`), `"room.{id}"`},
		"only {id}":           {quiz(`["quiz:{id}"]`), `"quiz:{id}"`},
		"two {id}":            {quiz(`["quiz:room.{id}.{id}"]`), `"quiz:room.{id}.{id}"`},
		"channel in two apps": {quiz(room) + entry("other", "KEY_OTHER", room), "both"},
		"bad rate_limit":      {quiz(room) + "    rate_limit: 5/d\n", "rate_limit"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := load(t, tt.yaml)
			if err == nil {
				t.Fatal("no error")
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error %q does not mention %q", err, tt.want)
			}
			if strings.Contains(err.Error(), "secret") {
				t.Errorf("error leaks a key: %q", err)
			}
		})
	}
}

func TestLoadMissingFile(t *testing.T) {
	_, err := Load(filepath.Join(t.TempDir(), "none.yml"), testEnv)
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("err = %v, want a missing file error", err)
	}
}

// The file we deploy must load and declare both quiz and chat apps with their channels.
func TestDeployedFile(t *testing.T) {
	reg, err := Load("../../../../../infra/gateway/apps.yml", func(name string) string {
		return map[string]string{
			"GATEWAY_APP_KEY_QUIZ": "k-quiz",
			"GATEWAY_APP_KEY_CHAT": "k-chat",
		}[name]
	})
	if err != nil {
		t.Fatal(err)
	}
	quiz, ok := reg.Authenticate("quiz", "k-quiz")
	if !ok {
		t.Fatal("quiz app refused")
	}
	for _, channel := range []string{"quiz:room.1", "quiz:user.1", "quizstate:room.1"} {
		if !quiz.Allows(channel) {
			t.Errorf("quiz may not use %s", channel)
		}
	}
	if quiz.Allows("chat:room.1") {
		t.Error("quiz should not own chat:room.1")
	}

	chat, ok := reg.Authenticate("chat", "k-chat")
	if !ok {
		t.Fatal("chat app refused")
	}
	if !chat.ClientPublish || !chat.RateLimit.Enabled() {
		t.Errorf("chat app should enable client_publish and rate_limit: %+v", chat)
	}
	for _, channel := range []string{"chat:room.1", "chat:watch.1"} {
		if !chat.Allows(channel) {
			t.Errorf("chat may not use %s", channel)
		}
		found, ok := reg.FindByChannel(channel)
		if !ok || found.ID != "chat" {
			t.Errorf("FindByChannel(%s) = (%v, %v), want chat", channel, found, ok)
		}
	}
}
