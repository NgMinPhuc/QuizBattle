package grpcdelivery

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	realtimev1 "github.com/NgMinPhuc/QuizBattle/backend/api/gen/realtime/v1"
	"github.com/NgMinPhuc/QuizBattle/backend/realtime/internal/domain"
	"github.com/NgMinPhuc/QuizBattle/backend/realtime/internal/infra/appconfig"
	"github.com/NgMinPhuc/QuizBattle/backend/realtime/internal/infra/metrics"
	"github.com/NgMinPhuc/QuizBattle/backend/realtime/internal/infra/token"
	"github.com/NgMinPhuc/QuizBattle/backend/realtime/internal/usecase"
	"github.com/golang-jwt/jwt/v5"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type fakeBroker struct {
	err            error
	lastChannel    string
	lastID         string
	lastPayload    json.RawMessage
	calls          int
	presenceUsers  []string
	presenceErr    error
	unsubUser      string
	unsubChannel   string
	unsubscribeErr error
}

func (f *fakeBroker) Publish(_ context.Context, channel, id string, payload json.RawMessage) error {
	f.calls++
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
	rights map[string]domain.PublishRight
	setErr error
}

func newFakePermStore() *fakePermStore {
	return &fakePermStore{rights: make(map[string]domain.PublishRight)}
}

func (f *fakePermStore) SavePublishRight(_ context.Context, channel, userID string, right domain.PublishRight, _ time.Duration) error {
	f.rights[channel+":"+userID] = right
	return nil
}

func (f *fakePermStore) GetPublishRight(_ context.Context, channel, userID string) (domain.PublishRight, bool, error) {
	r, ok := f.rights[channel+":"+userID]
	return r, ok, nil
}

func (f *fakePermStore) SetCanPublish(_ context.Context, channel string, userIDs []string, canPublish bool) error {
	if f.setErr != nil {
		return f.setErr
	}
	for _, u := range userIDs {
		k := channel + ":" + u
		if r, ok := f.rights[k]; ok {
			r.CanPublish = canPublish
			f.rights[k] = r
		}
	}
	return nil
}

func (f *fakePermStore) AllowRate(_ context.Context, _, _ string, _ int, _ time.Duration) (bool, error) {
	return true, nil
}

func startTestServer(t *testing.T, broker usecase.Broker, perms usecase.PermissionStore) (realtimev1.RealtimeGatewayServiceClient, time.Time) {
	t.Helper()

	dir := t.TempDir()
	appsPath := filepath.Join(dir, "apps.yml")
	content := `apps:
  quiz:
    key_env: QUIZ_KEY
    channels: ["quiz:room.{id}", "quiz:user.{id}", "quizstate:room.{id}"]
  chat:
    key_env: CHAT_KEY
    channels: ["chat:room.{id}", "chat:watch.{id}"]
    client_publish: true
    rate_limit: "5/s"
`
	if err := os.WriteFile(appsPath, []byte(content), 0o600); err != nil {
		t.Fatalf("write apps.yml: %v", err)
	}
	apps, err := appconfig.Load(appsPath, func(k string) string {
		switch k {
		case "QUIZ_KEY":
			return "quiz-secret-key"
		case "CHAT_KEY":
			return "chat-secret-key"
		default:
			return ""
		}
	})
	if err != nil {
		t.Fatalf("appconfig.Load: %v", err)
	}

	fixedNow := time.Unix(1766390400, 0).UTC()
	tokens, err := token.NewIssuer("conn-secret", "sub-secret", func() time.Time { return fixedNow })
	if err != nil {
		t.Fatalf("token.NewIssuer: %v", err)
	}

	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	collector := metrics.NewCollector()
	gw := usecase.NewGateway(apps, tokens, broker, perms, collector, logger)
	grpcSrv := NewGRPCServer(NewServer(gw, logger), collector)

	lis := bufconn.Listen(1024 * 1024)
	go func() {
		_ = grpcSrv.Serve(lis)
	}()
	t.Cleanup(func() {
		grpcSrv.Stop()
		_ = lis.Close()
	})

	conn, err := grpc.NewClient(
		"passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return lis.DialContext(ctx)
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatalf("grpc.NewClient: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	return realtimev1.NewRealtimeGatewayServiceClient(conn), fixedNow
}

func authCtx(appID, appKey string) context.Context {
	return metadata.NewOutgoingContext(context.Background(), metadata.Pairs(
		"x-app-id", appID,
		"x-app-key", appKey,
	))
}

func TestServerAuthRejected(t *testing.T) {
	client, _ := startTestServer(t, &fakeBroker{}, newFakePermStore())

	cases := []struct {
		name string
		ctx  context.Context
	}{
		{"missing metadata", context.Background()},
		{"wrong key", authCtx("quiz", "wrong-key")},
		{"unknown app", authCtx("other", "quiz-secret-key")},
		{"missing key", metadata.NewOutgoingContext(context.Background(), metadata.Pairs("x-app-id", "quiz"))},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := client.IssueConnectionToken(tc.ctx, &realtimev1.IssueConnectionTokenRequest{UserId: "u1"})
			if status.Code(err) != codes.Unauthenticated {
				t.Fatalf("code = %v, want Unauthenticated (err=%v)", status.Code(err), err)
			}
		})
	}
}

func TestServerIssueTokens(t *testing.T) {
	perms := newFakePermStore()
	client, fixedNow := startTestServer(t, &fakeBroker{}, perms)
	ctx := authCtx("quiz", "quiz-secret-key")

	connResp, err := client.IssueConnectionToken(ctx, &realtimev1.IssueConnectionTokenRequest{UserId: "u1"})
	if err != nil {
		t.Fatalf("IssueConnectionToken: %v", err)
	}
	if !connResp.GetExpiresAt().AsTime().Equal(fixedNow.Add(token.TTL)) {
		t.Fatalf("expires_at = %v, want %v", connResp.GetExpiresAt().AsTime(), fixedNow.Add(token.TTL))
	}
	if _, err := jwt.Parse(connResp.GetToken(), func(*jwt.Token) (any, error) {
		return []byte("conn-secret"), nil
	}, jwt.WithTimeFunc(func() time.Time { return fixedNow })); err != nil {
		t.Fatalf("connection token invalid: %v", err)
	}

	subResp, err := client.IssueSubscriptionToken(ctx, &realtimev1.IssueSubscriptionTokenRequest{
		UserId:  "u1",
		Channel: "quiz:room.abc",
	})
	if err != nil {
		t.Fatalf("IssueSubscriptionToken: %v", err)
	}
	if _, err := jwt.Parse(subResp.GetToken(), func(*jwt.Token) (any, error) {
		return []byte("sub-secret"), nil
	}, jwt.WithTimeFunc(func() time.Time { return fixedNow })); err != nil {
		t.Fatalf("subscription token invalid: %v", err)
	}

	_, err = client.IssueSubscriptionToken(ctx, &realtimev1.IssueSubscriptionTokenRequest{
		UserId:  "u1",
		Channel: "chat:room.abc",
	})
	if status.Code(err) != codes.PermissionDenied {
		t.Fatalf("foreign channel code = %v, want PermissionDenied", status.Code(err))
	}

	// Chat app stores can_publish and display_name.
	chatCtx := authCtx("chat", "chat-secret-key")
	_, err = client.IssueSubscriptionToken(chatCtx, &realtimev1.IssueSubscriptionTokenRequest{
		UserId:      "u1",
		Channel:     "chat:room.abc",
		CanPublish:  true,
		DisplayName: "An",
	})
	if err != nil {
		t.Fatalf("chat IssueSubscriptionToken: %v", err)
	}
	if got := perms.rights["chat:room.abc:u1"]; !got.CanPublish || got.DisplayName != "An" {
		t.Fatalf("stored right = %+v, want CanPublish=true DisplayName=An", got)
	}

	_, err = client.IssueConnectionToken(ctx, &realtimev1.IssueConnectionTokenRequest{})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("empty user_id code = %v, want InvalidArgument", status.Code(err))
	}
}

func TestServerPublishEnvelopeAndValidation(t *testing.T) {
	broker := &fakeBroker{}
	client, _ := startTestServer(t, broker, newFakePermStore())
	ctx := authCtx("quiz", "quiz-secret-key")

	sentAt := time.UnixMilli(1766390400123).UTC()
	rawData := []byte(`{"session_id":"0194f3a2","count":3,"nested":{"ok":true}}`)

	_, err := client.Publish(ctx, &realtimev1.PublishRequest{
		Message: &realtimev1.Message{
			Channel:  "quiz:room.1",
			Type:     "question.opened",
			Id:       "01JGX123",
			SentAt:   timestamppb.New(sentAt),
			DataJson: rawData,
		},
	})
	if err != nil {
		t.Fatalf("Publish: %v", err)
	}

	if broker.calls != 1 || broker.lastChannel != "quiz:room.1" || broker.lastID != "01JGX123" {
		t.Fatalf("unexpected publish call: calls=%d ch=%q id=%q", broker.calls, broker.lastChannel, broker.lastID)
	}

	var env struct {
		V    int             `json:"v"`
		App  string          `json:"app"`
		Type string          `json:"type"`
		ID   string          `json:"id"`
		TS   int64           `json:"ts"`
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(broker.lastPayload, &env); err != nil {
		t.Fatalf("unmarshal envelope: %v", err)
	}
	if env.V != 1 || env.App != "quiz" || env.Type != "question.opened" || env.ID != "01JGX123" || env.TS != 1766390400123 {
		t.Fatalf("unexpected envelope: %+v", env)
	}
	if string(env.Data) != string(rawData) {
		t.Fatalf("data = %s, want %s (must pass through unchanged)", env.Data, rawData)
	}

	badRequests := []struct {
		name string
		req  *realtimev1.PublishRequest
	}{
		{"nil message", &realtimev1.PublishRequest{}},
		{"empty channel", &realtimev1.PublishRequest{Message: &realtimev1.Message{Type: "t", Id: "i", SentAt: timestamppb.New(sentAt), DataJson: []byte(`{}`)}}},
		{"missing id", &realtimev1.PublishRequest{Message: &realtimev1.Message{Channel: "quiz:room.1", Type: "t", SentAt: timestamppb.New(sentAt), DataJson: []byte(`{}`)}}},
		{"missing type", &realtimev1.PublishRequest{Message: &realtimev1.Message{Channel: "quiz:room.1", Id: "i", SentAt: timestamppb.New(sentAt), DataJson: []byte(`{}`)}}},
		{"missing sent_at", &realtimev1.PublishRequest{Message: &realtimev1.Message{Channel: "quiz:room.1", Type: "t", Id: "i", DataJson: []byte(`{}`)}}},
		{"data_json is array", &realtimev1.PublishRequest{Message: &realtimev1.Message{Channel: "quiz:room.1", Type: "t", Id: "i", SentAt: timestamppb.New(sentAt), DataJson: []byte(`[1,2]`)}}},
		{"data_json is null", &realtimev1.PublishRequest{Message: &realtimev1.Message{Channel: "quiz:room.1", Type: "t", Id: "i", SentAt: timestamppb.New(sentAt), DataJson: []byte(`null`)}}},
		{"data_json is invalid json", &realtimev1.PublishRequest{Message: &realtimev1.Message{Channel: "quiz:room.1", Type: "t", Id: "i", SentAt: timestamppb.New(sentAt), DataJson: []byte(`{bad`)}}},
		{"data_json is empty", &realtimev1.PublishRequest{Message: &realtimev1.Message{Channel: "quiz:room.1", Type: "t", Id: "i", SentAt: timestamppb.New(sentAt)}}},
	}
	for _, tc := range badRequests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := client.Publish(ctx, tc.req)
			if status.Code(err) != codes.InvalidArgument {
				t.Fatalf("code = %v, want InvalidArgument (err=%v)", status.Code(err), err)
			}
		})
	}
}

func TestServerPublishUnavailable(t *testing.T) {
	broker := &fakeBroker{err: errors.New("all centrifugo nodes failed")}
	client, _ := startTestServer(t, broker, newFakePermStore())
	ctx := authCtx("quiz", "quiz-secret-key")

	_, err := client.Publish(ctx, &realtimev1.PublishRequest{
		Message: &realtimev1.Message{
			Channel:  "quiz:room.1",
			Type:     "question.opened",
			Id:       "id-1",
			SentAt:   timestamppb.New(time.Now()),
			DataJson: []byte(`{"ok":true}`),
		},
	})
	if status.Code(err) != codes.Unavailable {
		t.Fatalf("code = %v, want Unavailable (err=%v)", status.Code(err), err)
	}
}

func TestServerPublishBatchPresenceUnsubscribeSetCanPublish(t *testing.T) {
	broker := &fakeBroker{presenceUsers: []string{"u1", "u2"}}
	perms := newFakePermStore()
	client, _ := startTestServer(t, broker, perms)
	quizCtx := authCtx("quiz", "quiz-secret-key")
	chatCtx := authCtx("chat", "chat-secret-key")

	// PublishBatch reports per-message results.
	sentAt := timestamppb.New(time.UnixMilli(1766390400123).UTC())
	batchResp, err := client.PublishBatch(quizCtx, &realtimev1.PublishBatchRequest{
		Messages: []*realtimev1.Message{
			{Channel: "quiz:user.1", Type: "user.answer_result", Id: "m1", SentAt: sentAt, DataJson: []byte(`{}`)},
			{Channel: "chat:room.1", Type: "user.answer_result", Id: "m2", SentAt: sentAt, DataJson: []byte(`{}`)},
			{Channel: "quiz:user.2", Type: "", Id: "m3", SentAt: sentAt, DataJson: []byte(`{}`)},
		},
	})
	if err != nil {
		t.Fatalf("PublishBatch: %v", err)
	}
	res := batchResp.GetResults()
	if len(res) != 3 ||
		res[0].GetError() != realtimev1.PublishError_PUBLISH_ERROR_UNSPECIFIED ||
		res[1].GetError() != realtimev1.PublishError_PUBLISH_ERROR_CHANNEL_NOT_ALLOWED ||
		res[2].GetError() != realtimev1.PublishError_PUBLISH_ERROR_INVALID_MESSAGE {
		t.Fatalf("unexpected batch results: %+v", res)
	}

	// GetPresence returns deduplicated users.
	presResp, err := client.GetPresence(quizCtx, &realtimev1.GetPresenceRequest{Channel: "quiz:room.1"})
	if err != nil || len(presResp.GetUserIds()) != 2 {
		t.Fatalf("GetPresence = (%v, %v), want 2 users", presResp.GetUserIds(), err)
	}

	// Unsubscribe removes user from channel.
	if _, err := client.Unsubscribe(quizCtx, &realtimev1.UnsubscribeRequest{UserId: "u1", Channel: "quiz:room.1"}); err != nil {
		t.Fatalf("Unsubscribe: %v", err)
	}
	if broker.unsubUser != "u1" || broker.unsubChannel != "quiz:room.1" {
		t.Fatalf("Unsubscribe got (%q, %q)", broker.unsubUser, broker.unsubChannel)
	}

	// SetCanPublish toggles stored permission.
	perms.rights["chat:room.1:u1"] = domain.PublishRight{CanPublish: true, DisplayName: "An"}
	if _, err := client.SetCanPublish(chatCtx, &realtimev1.SetCanPublishRequest{
		Channel:    "chat:room.1",
		UserIds:    []string{"u1"},
		CanPublish: false,
	}); err != nil {
		t.Fatalf("SetCanPublish: %v", err)
	}
	if perms.rights["chat:room.1:u1"].CanPublish {
		t.Fatal("expected CanPublish to be false after SetCanPublish")
	}
}

func TestRecoveryInterceptorCatchesPanic(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	interceptor := RecoveryInterceptor(logger)
	_, err := interceptor(context.Background(), nil, &grpc.UnaryServerInfo{FullMethod: "/test/Panic"}, func(context.Context, any) (any, error) {
		panic("boom")
	})
	if status.Code(err) != codes.Internal {
		t.Fatalf("code = %v, want Internal", status.Code(err))
	}
}
