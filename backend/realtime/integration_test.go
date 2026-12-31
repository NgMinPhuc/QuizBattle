//go:build integration

// Package realtime_test runs end-to-end integration tests against a live Centrifugo instance
// and in-process realtime gateway instances (run with -tags=integration).
package realtime_test

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	realtimev1 "github.com/NgMinPhuc/QuizBattle/backend/api/gen/realtime/v1"
	grpcdelivery "github.com/NgMinPhuc/QuizBattle/backend/realtime/internal/delivery/grpc"
	"github.com/NgMinPhuc/QuizBattle/backend/realtime/internal/infra/appconfig"
	"github.com/NgMinPhuc/QuizBattle/backend/realtime/internal/infra/centrifugo"
	"github.com/NgMinPhuc/QuizBattle/backend/realtime/internal/infra/token"
	"github.com/NgMinPhuc/QuizBattle/backend/realtime/internal/usecase"
	"github.com/centrifugal/centrifuge-go"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// testEnv holds connection details and secrets loaded from the test environment.
type testEnv struct {
	centrifugoAPIURL string
	centrifugoWSURL  string
	apiKey           string
	connSecret       string
	subSecret        string
	appsFile         string
	quizAppKey       string
}

func loadTestEnv(t *testing.T) testEnv {
	t.Helper()
	req := func(name string) string {
		v := os.Getenv(name)
		if v == "" {
			t.Fatalf("missing required env %s (source infra/test.env first)", name)
		}
		return v
	}
	port := os.Getenv("CENTRIFUGO_PORT")
	if port == "" {
		port = "18000"
	}
	appsFile := os.Getenv("GATEWAY_APPS_FILE")
	if appsFile == "" {
		appsFile = "infra/gateway/apps.yml"
	}
	if _, err := os.Stat(appsFile); err != nil {
		for _, prefix := range []string{"..", filepath.Join("..", "..")} {
			candidate := filepath.Join(prefix, appsFile)
			if _, statErr := os.Stat(candidate); statErr == nil {
				appsFile = candidate
				break
			}
		}
	}
	return testEnv{
		centrifugoAPIURL: fmt.Sprintf("http://127.0.0.1:%s/api", port),
		centrifugoWSURL:  fmt.Sprintf("ws://127.0.0.1:%s/connection/websocket", port),
		apiKey:           req("CENTRIFUGO_API_KEY"),
		connSecret:       req("CENTRIFUGO_HMAC_SECRET"),
		subSecret:        req("CENTRIFUGO_SUB_HMAC_SECRET"),
		appsFile:         appsFile,
		quizAppKey:       req("GATEWAY_APP_KEY_QUIZ"),
	}
}

// runningGateway wraps an in-process gRPC gateway server and its test client connection.
type runningGateway struct {
	addr    string
	server  *grpc.Server
	lis     net.Listener
	conn    *grpc.ClientConn
	client  realtimev1.RealtimeGatewayServiceClient
	stopMu  sync.Mutex
	stopped bool
}

func startGateway(t *testing.T, env testEnv, bindAddr string) *runningGateway {
	t.Helper()
	if bindAddr == "" {
		bindAddr = "127.0.0.1:0"
	}

	apps, err := appconfig.Load(env.appsFile, func(name string) string {
		if name == "GATEWAY_APP_KEY_QUIZ" {
			return env.quizAppKey
		}
		if name == "GATEWAY_APP_KEY_CHAT" {
			if v := os.Getenv(name); v != "" {
				return v
			}
			return env.quizAppKey
		}
		return os.Getenv(name)
	})
	if err != nil {
		t.Fatalf("appconfig.Load: %v", err)
	}
	tokens, err := token.NewIssuer(env.connSecret, env.subSecret, time.Now)
	if err != nil {
		t.Fatalf("token.NewIssuer: %v", err)
	}
	cfClient, err := centrifugo.NewClient([]string{env.centrifugoAPIURL}, env.apiKey, centrifugo.DefaultNodeTimeout)
	if err != nil {
		t.Fatalf("centrifugo.NewClient: %v", err)
	}

	var lc net.ListenConfig
	lis, err := lc.Listen(context.Background(), "tcp", bindAddr)
	if err != nil {
		t.Fatalf("listen %s: %v", bindAddr, err)
	}

	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	gwUC := usecase.NewGateway(apps, tokens, cfClient, nil, nil, logger)
	srv := grpcdelivery.NewGRPCServer(grpcdelivery.NewServer(gwUC, logger), nil)
	go func() {
		_ = srv.Serve(lis)
	}()

	conn, err := grpc.NewClient(lis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		srv.Stop()
		_ = lis.Close()
		t.Fatalf("grpc.NewClient: %v", err)
	}

	gw := &runningGateway{
		addr:   lis.Addr().String(),
		server: srv,
		lis:    lis,
		conn:   conn,
		client: realtimev1.NewRealtimeGatewayServiceClient(conn),
	}
	t.Cleanup(gw.Stop)
	return gw
}

func (g *runningGateway) Stop() {
	g.stopMu.Lock()
	defer g.stopMu.Unlock()
	if g.stopped {
		return
	}
	g.stopped = true
	_ = g.conn.Close()
	g.server.Stop()
	_ = g.lis.Close()
}

// StopServerOnly stops the server and listener while keeping the client conn open
// to simulate an abrupt gateway outage against an existing gRPC client.
func (g *runningGateway) StopServerOnly() {
	g.stopMu.Lock()
	defer g.stopMu.Unlock()
	if g.stopped {
		return
	}
	g.stopped = true
	g.server.Stop()
	_ = g.lis.Close()
}

type receivedEnvelope struct {
	V    int             `json:"v"`
	App  string          `json:"app"`
	Type string          `json:"type"`
	ID   string          `json:"id"`
	TS   int64           `json:"ts"`
	Data json.RawMessage `json:"data"`
}

// wsClient wraps a Centrifugo WebSocket client and collects received envelopes and latencies.
type wsClient struct {
	client  *centrifuge.Client
	sub     *centrifuge.Subscription
	mu      sync.Mutex
	msgs    []receivedEnvelope
	latMs   []int64
	notifyC chan struct{}
}

func connectWSClient(t *testing.T, env testEnv, gw *runningGateway, userID, channel string) *wsClient {
	t.Helper()
	ctx, cancel := context.WithTimeout(quizCtx(env), 5*time.Second)
	defer cancel()

	connResp, err := gw.client.IssueConnectionToken(ctx, &realtimev1.IssueConnectionTokenRequest{UserId: userID})
	if err != nil {
		t.Fatalf("IssueConnectionToken(%s): %v", userID, err)
	}
	subResp, err := gw.client.IssueSubscriptionToken(ctx, &realtimev1.IssueSubscriptionTokenRequest{
		UserId:  userID,
		Channel: channel,
	})
	if err != nil {
		t.Fatalf("IssueSubscriptionToken(%s, %s): %v", userID, channel, err)
	}

	c := centrifuge.NewJsonClient(env.centrifugoWSURL, centrifuge.Config{
		Token: connResp.GetToken(),
	})

	connectedCh := make(chan struct{}, 1)
	c.OnConnected(func(centrifuge.ConnectedEvent) {
		select {
		case connectedCh <- struct{}{}:
		default:
		}
	})

	sub, err := c.NewSubscription(channel, centrifuge.SubscriptionConfig{
		Token: subResp.GetToken(),
	})
	if err != nil {
		t.Fatalf("NewSubscription: %v", err)
	}

	wc := &wsClient{
		client:  c,
		sub:     sub,
		notifyC: make(chan struct{}, 1),
	}

	sub.OnPublication(func(e centrifuge.PublicationEvent) {
		var envMsg receivedEnvelope
		if err := json.Unmarshal(e.Data, &envMsg); err != nil {
			t.Errorf("unmarshal publication: %v", err)
			return
		}
		nowMs := time.Now().UnixMilli()
		wc.mu.Lock()
		wc.msgs = append(wc.msgs, envMsg)
		if envMsg.TS > 0 {
			wc.latMs = append(wc.latMs, max(0, nowMs-envMsg.TS))
		}
		wc.mu.Unlock()
		select {
		case wc.notifyC <- struct{}{}:
		default:
		}
	})

	subscribedCh := make(chan struct{}, 1)
	sub.OnSubscribed(func(centrifuge.SubscribedEvent) {
		select {
		case subscribedCh <- struct{}{}:
		default:
		}
	})

	if err := c.Connect(); err != nil {
		t.Fatalf("Connect(%s): %v", userID, err)
	}
	t.Cleanup(c.Close)

	select {
	case <-connectedCh:
	case <-time.After(5 * time.Second):
		t.Fatalf("client %s timed out waiting for connected", userID)
	}

	if err := sub.Subscribe(); err != nil {
		t.Fatalf("Subscribe(%s): %v", userID, err)
	}
	select {
	case <-subscribedCh:
	case <-time.After(5 * time.Second):
		t.Fatalf("client %s timed out waiting for subscribed", userID)
	}

	return wc
}

func (w *wsClient) waitForCount(t *testing.T, want int, timeout time.Duration) []receivedEnvelope {
	t.Helper()
	deadline := time.NewTimer(timeout)
	defer deadline.Stop()
	for {
		w.mu.Lock()
		got := len(w.msgs)
		if got >= want {
			out := append([]receivedEnvelope(nil), w.msgs...)
			w.mu.Unlock()
			return out
		}
		w.mu.Unlock()
		select {
		case <-w.notifyC:
		case <-deadline.C:
			w.mu.Lock()
			got = len(w.msgs)
			w.mu.Unlock()
			t.Fatalf("timed out waiting for %d messages, got %d", want, got)
		}
	}
}

func (w *wsClient) waitForID(t *testing.T, targetID string, timeout time.Duration) []receivedEnvelope {
	t.Helper()
	deadline := time.NewTimer(timeout)
	defer deadline.Stop()
	for {
		w.mu.Lock()
		for _, m := range w.msgs {
			if m.ID == targetID {
				out := append([]receivedEnvelope(nil), w.msgs...)
				w.mu.Unlock()
				return out
			}
		}
		w.mu.Unlock()
		select {
		case <-w.notifyC:
		case <-deadline.C:
			t.Fatalf("timed out waiting for message id %q", targetID)
		}
	}
}

func quizCtx(env testEnv) context.Context {
	return metadata.NewOutgoingContext(context.Background(), metadata.Pairs(
		"x-app-id", "quiz",
		"x-app-key", env.quizAppKey,
	))
}

func runSuffix() string {
	var b [4]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func publishSeq(t *testing.T, env testEnv, gw *runningGateway, channel, id string, seq int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(quizCtx(env), 5*time.Second)
	defer cancel()
	_, err := gw.client.Publish(ctx, &realtimev1.PublishRequest{
		Message: &realtimev1.Message{
			Channel:  channel,
			Type:     "question.opened",
			Id:       id,
			SentAt:   timestamppb.Now(),
			DataJson: []byte(fmt.Sprintf(`{"seq":%d}`, seq)),
		},
	})
	if err != nil {
		t.Fatalf("Publish(id=%s, seq=%d): %v", id, seq, err)
	}
}

// TestIntegrationTwentyClientsHundredMessagesInOrder verifies fan-out, envelope fields,
// per-client ordering, and logs p95 end-to-end delivery latency.
func TestIntegrationTwentyClientsHundredMessagesInOrder(t *testing.T) {
	env := loadTestEnv(t)
	gw := startGateway(t, env, "")
	channel := "quiz:room.order-" + runSuffix()

	const numClients = 20
	const numMessages = 100

	clients := make([]*wsClient, numClients)
	for i := range numClients {
		clients[i] = connectWSClient(t, env, gw, fmt.Sprintf("user-%d", i), channel)
	}

	for seq := 1; seq <= numMessages; seq++ {
		publishSeq(t, env, gw, channel, fmt.Sprintf("order-%s-%d", channel, seq), seq)
	}

	var allLat []int64
	for i, c := range clients {
		msgs := c.waitForCount(t, numMessages, 10*time.Second)
		if len(msgs) != numMessages {
			t.Fatalf("client %d got %d messages, want %d", i, len(msgs), numMessages)
		}
		for idx, m := range msgs {
			if m.V != 1 || m.App != "quiz" || m.Type != "question.opened" {
				t.Fatalf("client %d msg %d bad envelope: %+v", i, idx, m)
			}
			var data struct {
				Seq int `json:"seq"`
			}
			if err := json.Unmarshal(m.Data, &data); err != nil {
				t.Fatalf("unmarshal data: %v", err)
			}
			if data.Seq != idx+1 {
				t.Fatalf("client %d msg %d seq = %d, want %d", i, idx, data.Seq, idx+1)
			}
		}
		c.mu.Lock()
		allLat = append(allLat, c.latMs...)
		c.mu.Unlock()
	}

	slices.Sort(allLat)
	p95 := allLat[len(allLat)*95/100]
	t.Logf("20 clients x 100 messages delivered in order; p95 latency = %d ms", p95)
}

// TestIntegrationDuplicateIDDeliveredOnce verifies Centrifugo idempotency_key deduplication
// when the same message ID is published twice.
func TestIntegrationDuplicateIDDeliveredOnce(t *testing.T) {
	env := loadTestEnv(t)
	gw := startGateway(t, env, "")
	channel := "quiz:room.dedup-" + runSuffix()

	c := connectWSClient(t, env, gw, "user-dedup", channel)

	dupID := "dup-" + runSuffix()
	endID := "end-" + runSuffix()
	publishSeq(t, env, gw, channel, dupID, 1)
	publishSeq(t, env, gw, channel, dupID, 1)
	publishSeq(t, env, gw, channel, endID, 2)

	msgs := c.waitForID(t, endID, 5*time.Second)
	if len(msgs) != 2 {
		t.Fatalf("got %d messages (%+v), want 2 (duplicate id must arrive once)", len(msgs), msgs)
	}
	if msgs[0].ID != dupID || msgs[1].ID != endID {
		t.Fatalf("ids = [%s, %s], want [%s, %s]", msgs[0].ID, msgs[1].ID, dupID, endID)
	}
}

// TestIntegrationTwoGatewaysAndOneStops verifies stateless horizontal scaling:
// two gateways can publish to the same channel and stopping one does not affect the other.
func TestIntegrationTwoGatewaysAndOneStops(t *testing.T) {
	env := loadTestEnv(t)
	gw1 := startGateway(t, env, "")
	gw2 := startGateway(t, env, "")
	channel := "quiz:room.two-" + runSuffix()

	c := connectWSClient(t, env, gw1, "user-two", channel)

	id1 := "gw1-" + runSuffix()
	id2 := "gw2-" + runSuffix()
	id3 := "gw2-after-stop-" + runSuffix()

	publishSeq(t, env, gw1, channel, id1, 1)
	publishSeq(t, env, gw2, channel, id2, 2)

	gw1.Stop()

	publishSeq(t, env, gw2, channel, id3, 3)

	msgs := c.waitForID(t, id3, 5*time.Second)
	if len(msgs) != 3 {
		t.Fatalf("got %d messages, want 3", len(msgs))
	}
	if msgs[0].ID != id1 || msgs[1].ID != id2 || msgs[2].ID != id3 {
		t.Fatalf("unexpected ids: %+v", msgs)
	}
}

// TestIntegrationGatewayDownAndBackUpRetry verifies fail-fast behavior during gateway outage,
// WebSocket survival on Centrifugo, and idempotent retry once the gateway returns.
func TestIntegrationGatewayDownAndBackUpRetry(t *testing.T) {
	env := loadTestEnv(t)
	gw := startGateway(t, env, "")
	addr := gw.addr
	channel := "quiz:room.down-" + runSuffix()

	c := connectWSClient(t, env, gw, "user-down", channel)

	// Send one message while gateway is up, then stop the gateway.
	retryID := "retry-" + runSuffix()
	publishSeq(t, env, gw, channel, retryID, 1)
	c.waitForID(t, retryID, 5*time.Second)

	gw.StopServerOnly()

	// Publish while gateway is down must fail within the caller's deadline.
	ctx, cancel := context.WithTimeout(quizCtx(env), time.Second)
	defer cancel()
	start := time.Now()
	_, err := gw.client.Publish(ctx, &realtimev1.PublishRequest{
		Message: &realtimev1.Message{
			Channel:  channel,
			Type:     "question.opened",
			Id:       retryID,
			SentAt:   timestamppb.Now(),
			DataJson: []byte(`{"seq":1}`),
		},
	})
	elapsed := time.Since(start)
	if err == nil {
		t.Fatal("expected publish to fail while gateway is stopped")
	}
	if elapsed > 2*time.Second {
		t.Fatalf("publish took %v, expected failure within caller deadline", elapsed)
	}
	if code := status.Code(err); code != codes.Unavailable && code != codes.DeadlineExceeded {
		t.Fatalf("unexpected error code while gateway down: %v (%v)", code, err)
	}

	// WebSocket client must remain connected to Centrifugo even when gateway is down.
	if state := c.client.State(); state != centrifuge.StateConnected {
		t.Fatalf("client state = %v, want StateConnected while gateway is down", state)
	}

	// Bring gateway back up on the same address and retry with the same id.
	gwBack := startGateway(t, env, addr)
	publishSeq(t, env, gwBack, channel, retryID, 1)

	endID := "after-back-" + runSuffix()
	publishSeq(t, env, gwBack, channel, endID, 2)

	msgs := c.waitForID(t, endID, 5*time.Second)
	if len(msgs) != 2 {
		t.Fatalf("got %d messages (%+v), want 2 (retried id must arrive once)", len(msgs), msgs)
	}
	if msgs[0].ID != retryID || msgs[1].ID != endID {
		t.Fatalf("ids = [%s, %s], want [%s, %s]", msgs[0].ID, msgs[1].ID, retryID, endID)
	}
}
