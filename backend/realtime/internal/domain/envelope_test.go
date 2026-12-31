package domain

import (
	"errors"
	"testing"
	"time"
)

func TestAppAllows(t *testing.T) {
	a := NewApp("quiz", "secret", []string{"quiz:room.", "quiz:user.", "quizstate:room."})
	tests := map[string]bool{
		"quiz:room.1": true,
		"quiz:room.0194f3a2-7c10-7b3e-9d52-4e8a1c6f0b27": true,
		"quiz:user.an_1":   true,
		"quizstate:room.1": true,
		"":                 false,
		"quiz:room":        false,
		"quiz:room.":       false,
		"quiz:room.1.2":    false,
		"quiz:room.1:2":    false,
		"quiz:room.1 ":     false,
		"quiz:room.1\n":    false,
		"quiz:room.*":      false,
		"quiz:room.{id}":   false,
		"quiz:room.#1,2":   false,
		"quiz:room.é":      false,
		"quiz:roomx1":      false,
		"xquiz:room.1":     false,
		"QUIZ:room.1":      false,
		"quizstate:user.1": false,
		"other:room.1":     false,
	}
	for ch, want := range tests {
		if got := a.Allows(ch); got != want {
			t.Errorf("Allows(%q) = %v, want %v", ch, got, want)
		}
	}
}

func TestNewEnvelope(t *testing.T) {
	ts := time.UnixMilli(1766390400123).UTC()
	raw := []byte(`{"session_id":"abc","n":1}`)

	env, err := NewEnvelope("quiz", "question.opened", "id-1", ts, raw)
	if err != nil {
		t.Fatalf("NewEnvelope: %v", err)
	}
	if env.V != EnvelopeVersion || env.App != "quiz" || env.Type != "question.opened" || env.ID != "id-1" || env.TS != 1766390400123 {
		t.Fatalf("unexpected envelope: %+v", env)
	}
	if string(env.Data) != string(raw) {
		t.Fatalf("data = %s, want %s", env.Data, raw)
	}

	bad := []struct {
		name     string
		app, typ string
		id       string
		sentAt   time.Time
		data     []byte
	}{
		{"empty app", "", "t", "i", ts, []byte(`{}`)},
		{"empty id", "quiz", "t", "", ts, []byte(`{}`)},
		{"empty type", "quiz", "", "i", ts, []byte(`{}`)},
		{"zero time", "quiz", "t", "i", time.Time{}, []byte(`{}`)},
		{"array data", "quiz", "t", "i", ts, []byte(`[1,2]`)},
		{"null data", "quiz", "t", "i", ts, []byte(`null`)},
		{"invalid json", "quiz", "t", "i", ts, []byte(`{bad`)},
		{"empty data", "quiz", "t", "i", ts, nil},
	}
	for _, tc := range bad {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewEnvelope(tc.app, tc.typ, tc.id, tc.sentAt, tc.data)
			if !errors.Is(err, ErrInvalidArgument) {
				t.Fatalf("err = %v, want ErrInvalidArgument", err)
			}
		})
	}
}

func TestParseRateLimit(t *testing.T) {
	valid := map[string]RateLimit{
		"":      {},
		"5/s":   {Count: 5, Window: time.Second},
		"30/m":  {Count: 30, Window: time.Minute},
		"100/h": {Count: 100, Window: time.Hour},
	}
	for spec, want := range valid {
		got, err := ParseRateLimit(spec)
		if err != nil {
			t.Fatalf("ParseRateLimit(%q): %v", spec, err)
		}
		if got != want {
			t.Errorf("ParseRateLimit(%q) = %+v, want %+v", spec, got, want)
		}
	}

	for _, bad := range []string{"5", "0/s", "-1/s", "5/d", "abc/s"} {
		if _, err := ParseRateLimit(bad); err == nil {
			t.Errorf("ParseRateLimit(%q) succeeded, want error", bad)
		}
	}
}

func TestChannelPattern(t *testing.T) {
	if got := ChannelPattern("quiz:room.123"); got != "quiz:room" {
		t.Fatalf("ChannelPattern = %q, want quiz:room", got)
	}
	if got := ChannelPattern("invalid"); got != "unknown" {
		t.Fatalf("ChannelPattern(invalid) = %q, want unknown", got)
	}
}

func TestParseChatTextAndEnvelope(t *testing.T) {
	// Untrusted user_id/display_name fields in browser payload must be ignored.
	text, err := ParseChatText([]byte(`{"text":"  hello world  ","user_id":"spoof","display_name":"Admin"}`))
	if err != nil || text != "hello world" {
		t.Fatalf("ParseChatText = (%q, %v), want (hello world, nil)", text, err)
	}

	tooLong := make([]byte, MaxChatTextLen+1)
	for i := range tooLong {
		tooLong[i] = 'a'
	}
	badPayloads := [][]byte{
		[]byte(`{}`),
		[]byte(`{"text":"   "}`),
		[]byte(`{"text":"` + string(tooLong) + `"}`),
		[]byte(`not-json`),
	}
	for _, raw := range badPayloads {
		if _, err := ParseChatText(raw); !errors.Is(err, ErrInvalidArgument) {
			t.Errorf("ParseChatText(%s) err = %v, want ErrInvalidArgument", raw, err)
		}
	}

	ts := time.UnixMilli(1766390400123).UTC()
	env, err := NewChatEnvelope("chat", "msg-1", ts, "u1", "An", "hello")
	if err != nil {
		t.Fatalf("NewChatEnvelope: %v", err)
	}
	if env.Type != EventTypeChatMessage || env.App != "chat" || env.ID != "msg-1" {
		t.Fatalf("unexpected chat envelope: %+v", env)
	}
}
