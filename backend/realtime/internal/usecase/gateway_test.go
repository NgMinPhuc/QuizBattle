package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/NgMinPhuc/QuizBattle/backend/realtime/internal/domain"
)

type fakeRegistry struct {
	apps map[string]*domain.App
}

func (f *fakeRegistry) Authenticate(id, key string) (*domain.App, bool) {
	a, ok := f.apps[id]
	if !ok || !a.VerifyKey(key) {
		return nil, false
	}
	return a, true
}

func (f *fakeRegistry) FindByChannel(channel string) (*domain.App, bool) {
	for _, a := range f.apps {
		if a.Allows(channel) {
			return a, true
		}
	}
	return nil, false
}

type fakeSigner struct {
	exp time.Time
}

func (f *fakeSigner) ConnectionToken(userID string) (string, time.Time, error) {
	return "conn:" + userID, f.exp, nil
}

func (f *fakeSigner) SubscriptionToken(userID, channel string) (string, time.Time, error) {
	return "sub:" + userID + ":" + channel, f.exp, nil
}

type fakeBroker struct {
	err            error
	lastChannel    string
	lastID         string
	lastPayload    json.RawMessage
	presenceUsers  []string
	presenceErr    error
	unsubUser      string
	unsubChannel   string
	unsubscribeErr error
}

func (f *fakeBroker) Publish(_ context.Context, channel, id string, payload json.RawMessage) error {
	f.lastChannel = channel
	f.lastID = id
	f.lastPayload = append(json.RawMessage(nil), payload...)
	return f.err
}

func (f *fakeBroker) Presence(_ context.Context, _ string) ([]string, error) {
	return f.presenceUsers, f.presenceErr
}

func (f *fakeBroker) Unsubscribe(_ context.Context, userID, channel string) error {
	f.unsubUser = userID
	f.unsubChannel = channel
	return f.unsubscribeErr
}

type fakePermStore struct {
	rights  map[string]domain.PublishRight
	counts  map[string]int
	saveErr error
	getErr  error
	setErr  error
	rateErr error
}

func newFakePermStore() *fakePermStore {
	return &fakePermStore{
		rights: make(map[string]domain.PublishRight),
		counts: make(map[string]int),
	}
}

func (f *fakePermStore) key(ch, u string) string { return ch + ":" + u }

func (f *fakePermStore) SavePublishRight(_ context.Context, channel, userID string, right domain.PublishRight, _ time.Duration) error {
	if f.saveErr != nil {
		return f.saveErr
	}
	f.rights[f.key(channel, userID)] = right
	return nil
}

func (f *fakePermStore) GetPublishRight(_ context.Context, channel, userID string) (domain.PublishRight, bool, error) {
	if f.getErr != nil {
		return domain.PublishRight{}, false, f.getErr
	}
	r, ok := f.rights[f.key(channel, userID)]
	return r, ok, nil
}

func (f *fakePermStore) SetCanPublish(_ context.Context, channel string, userIDs []string, canPublish bool) error {
	if f.setErr != nil {
		return f.setErr
	}
	for _, u := range userIDs {
		k := f.key(channel, u)
		if r, ok := f.rights[k]; ok {
			r.CanPublish = canPublish
			f.rights[k] = r
		}
	}
	return nil
}

func (f *fakePermStore) AllowRate(_ context.Context, channel, userID string, limit int, _ time.Duration) (bool, error) {
	if f.rateErr != nil {
		return false, f.rateErr
	}
	k := f.key(channel, userID)
	f.counts[k]++
	return f.counts[k] <= limit, nil
}

func newTestGateway(broker Broker, perms PermissionStore) (*Gateway, *domain.App, *domain.App) {
	quiz := domain.NewApp("quiz", "secret", []string{"quiz:room.", "quiz:user."})
	chat := domain.NewAppWithOptions("chat", "chat-secret", []string{"chat:room.", "chat:watch."}, true, domain.RateLimit{Count: 2, Window: time.Second})
	reg := &fakeRegistry{apps: map[string]*domain.App{"quiz": quiz, "chat": chat}}
	signer := &fakeSigner{exp: time.Now().Add(15 * time.Minute).UTC()}
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	gw := NewGateway(reg, signer, broker, perms, nil, logger)
	return gw, quiz, chat
}

func TestGatewayAuthenticate(t *testing.T) {
	gw, _, _ := newTestGateway(&fakeBroker{}, newFakePermStore())
	if caller, err := gw.Authenticate("quiz", "secret"); err != nil || caller.ID != "quiz" {
		t.Fatalf("Authenticate valid failed: caller=%v err=%v", caller, err)
	}
	if _, err := gw.Authenticate("quiz", "wrong"); !errors.Is(err, domain.ErrUnauthenticated) {
		t.Fatalf("wrong key err = %v, want ErrUnauthenticated", err)
	}
	if _, err := gw.Authenticate("", "secret"); !errors.Is(err, domain.ErrUnauthenticated) {
		t.Fatalf("empty id err = %v, want ErrUnauthenticated", err)
	}
}

func TestGatewayIssueTokens(t *testing.T) {
	perms := newFakePermStore()
	gw, quiz, chat := newTestGateway(&fakeBroker{}, perms)
	ctx := context.Background()

	res, err := gw.IssueConnectionToken(quiz, "u1")
	if err != nil || res.Token != "conn:u1" {
		t.Fatalf("IssueConnectionToken: res=%+v err=%v", res, err)
	}
	if _, err := gw.IssueConnectionToken(quiz, ""); !errors.Is(err, domain.ErrInvalidArgument) {
		t.Fatalf("empty user err = %v, want ErrInvalidArgument", err)
	}

	sub, err := gw.IssueSubscriptionToken(ctx, quiz, "u1", "quiz:room.1", false, "")
	if err != nil || sub.Token != "sub:u1:quiz:room.1" {
		t.Fatalf("IssueSubscriptionToken: res=%+v err=%v", sub, err)
	}
	if _, err := gw.IssueSubscriptionToken(ctx, quiz, "u1", "chat:room.1", false, ""); !errors.Is(err, domain.ErrChannelNotAllowed) {
		t.Fatalf("foreign channel err = %v, want ErrChannelNotAllowed", err)
	}

	// For client_publish apps, issuing a subscription token persists can_publish and display_name.
	chatSub, err := gw.IssueSubscriptionToken(ctx, chat, "u1", "chat:room.1", true, "An")
	if err != nil || chatSub.Token != "sub:u1:chat:room.1" {
		t.Fatalf("chat IssueSubscriptionToken: res=%+v err=%v", chatSub, err)
	}
	got, ok, _ := perms.GetPublishRight(ctx, "chat:room.1", "u1")
	if !ok || !got.CanPublish || got.DisplayName != "An" {
		t.Fatalf("stored right = (%+v, %v), want CanPublish=true DisplayName=An", got, ok)
	}
}

func TestGatewayPublishAndBatch(t *testing.T) {
	broker := &fakeBroker{}
	gw, quiz, _ := newTestGateway(broker, newFakePermStore())
	ts := time.UnixMilli(1766390400123).UTC()

	err := gw.Publish(context.Background(), quiz, PublishInput{
		Channel:  "quiz:room.1",
		Type:     "question.opened",
		ID:       "msg-1",
		SentAt:   ts,
		DataJSON: []byte(`{"ok":true}`),
	})
	if err != nil {
		t.Fatalf("Publish: %v", err)
	}

	results, err := gw.PublishBatch(context.Background(), quiz, []PublishInput{
		{Channel: "quiz:user.1", Type: "user.answer_result", ID: "b1", SentAt: ts, DataJSON: []byte(`{}`)},
		{Channel: "chat:room.1", Type: "user.answer_result", ID: "b2", SentAt: ts, DataJSON: []byte(`{}`)},
		{Channel: "quiz:user.2", Type: "", ID: "b3", SentAt: ts, DataJSON: []byte(`{}`)},
	})
	if err != nil {
		t.Fatalf("PublishBatch: %v", err)
	}
	if len(results) != 3 ||
		results[0].Error != BatchErrorNone ||
		results[1].Error != BatchErrorChannelNotAllowed ||
		results[2].Error != BatchErrorInvalidMessage {
		t.Fatalf("unexpected batch results: %+v", results)
	}

	broker.err = errors.New("boom")
	err = gw.Publish(context.Background(), quiz, PublishInput{
		Channel:  "quiz:room.1",
		Type:     "question.opened",
		ID:       "msg-2",
		SentAt:   ts,
		DataJSON: []byte(`{}`),
	})
	if !errors.Is(err, domain.ErrUnavailable) {
		t.Fatalf("broker error = %v, want ErrUnavailable", err)
	}
}

func TestGatewayPresenceAndUnsubscribe(t *testing.T) {
	broker := &fakeBroker{presenceUsers: []string{"u1", "u2"}}
	gw, quiz, _ := newTestGateway(broker, newFakePermStore())
	ctx := context.Background()

	users, err := gw.GetPresence(ctx, quiz, "quiz:room.1")
	if err != nil || len(users) != 2 {
		t.Fatalf("GetPresence = (%v, %v), want 2 users", users, err)
	}
	if _, err := gw.GetPresence(ctx, quiz, "chat:room.1"); !errors.Is(err, domain.ErrChannelNotAllowed) {
		t.Fatalf("foreign presence err = %v, want ErrChannelNotAllowed", err)
	}

	if err := gw.Unsubscribe(ctx, quiz, "u1", "quiz:room.1"); err != nil {
		t.Fatalf("Unsubscribe: %v", err)
	}
	if broker.unsubUser != "u1" || broker.unsubChannel != "quiz:room.1" {
		t.Fatalf("Unsubscribe got (%q, %q)", broker.unsubUser, broker.unsubChannel)
	}
}

func TestGatewayHandleClientPublish(t *testing.T) {
	perms := newFakePermStore()
	gw, _, chat := newTestGateway(&fakeBroker{}, perms)
	ctx := context.Background()

	// Grant chat publish permission.
	if _, err := gw.IssueSubscriptionToken(ctx, chat, "u1", "chat:room.1", true, "An"); err != nil {
		t.Fatalf("IssueSubscriptionToken: %v", err)
	}

	// Valid publish returns wrapped envelope with server-attached user_id and display_name.
	raw, err := gw.HandleClientPublish(ctx, "u1", "chat:room.1", json.RawMessage(`{"text":"hi there"}`))
	if err != nil {
		t.Fatalf("HandleClientPublish #1: %v", err)
	}
	var env domain.Envelope
	if err := json.Unmarshal(raw, &env); err != nil {
		t.Fatalf("unmarshal envelope: %v", err)
	}
	var data domain.ChatMessageData
	if err := json.Unmarshal(env.Data, &data); err != nil {
		t.Fatalf("unmarshal data: %v", err)
	}
	if env.App != "chat" || env.Type != domain.EventTypeChatMessage || data.UserID != "u1" || data.DisplayName != "An" || data.Text != "hi there" {
		t.Fatalf("unexpected chat envelope: env=%+v data=%+v", env, data)
	}

	// Second message within limit (2/s) succeeds, third is rate limited.
	if _, err := gw.HandleClientPublish(ctx, "u1", "chat:room.1", json.RawMessage(`{"text":"second"}`)); err != nil {
		t.Fatalf("HandleClientPublish #2: %v", err)
	}
	if _, err := gw.HandleClientPublish(ctx, "u1", "chat:room.1", json.RawMessage(`{"text":"third"}`)); !errors.Is(err, domain.ErrRateLimited) {
		t.Fatalf("HandleClientPublish #3 err = %v, want ErrRateLimited", err)
	}

	// Turning off permission via SetCanPublish blocks subsequent messages.
	if err := gw.SetCanPublish(ctx, chat, "chat:room.1", []string{"u1"}, false); err != nil {
		t.Fatalf("SetCanPublish: %v", err)
	}
	if _, err := gw.HandleClientPublish(ctx, "u1", "chat:room.1", json.RawMessage(`{"text":"blocked"}`)); !errors.Is(err, domain.ErrPermissionDenied) {
		t.Fatalf("disabled user err = %v, want ErrPermissionDenied", err)
	}

	// Non-client-publish channel is denied.
	if _, err := gw.HandleClientPublish(ctx, "u1", "quiz:room.1", json.RawMessage(`{"text":"nope"}`)); !errors.Is(err, domain.ErrPermissionDenied) {
		t.Fatalf("quiz channel err = %v, want ErrPermissionDenied", err)
	}

	// Redis failure denies by default with ErrUnavailable.
	perms.getErr = errors.New("redis down")
	if _, err := gw.HandleClientPublish(ctx, "u1", "chat:room.1", json.RawMessage(`{"text":"hi"}`)); !errors.Is(err, domain.ErrUnavailable) {
		t.Fatalf("redis error = %v, want ErrUnavailable", err)
	}
}
