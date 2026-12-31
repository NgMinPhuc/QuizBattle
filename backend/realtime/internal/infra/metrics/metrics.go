// Package metrics collects low-cardinality gateway metrics and exposes Prometheus text format.
// Architectural role: infra adapter implementing observability ports without external dependencies.
package metrics

import (
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

// defaultBuckets covers sub-millisecond local calls up to multi-second failover timeouts.
var defaultBuckets = []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5}

type grpcReqKey struct {
	method string
	status string
}

type publishKey struct {
	pattern string
	result  string
}

type histogram struct {
	counts []uint64
	sum    float64
	total  uint64
}

func newHistogram() *histogram {
	return &histogram{counts: make([]uint64, len(defaultBuckets))}
}

func (h *histogram) observe(seconds float64) {
	if seconds < 0 {
		seconds = 0
	}
	for i, bound := range defaultBuckets {
		if seconds <= bound {
			h.counts[i]++
		}
	}
	h.sum += seconds
	h.total++
}

// Collector stores gateway counters and histograms safe for concurrent use.
type Collector struct {
	mu           sync.Mutex
	grpcReqs     map[grpcReqKey]uint64
	grpcDuration map[string]*histogram
	publishDur   map[publishKey]*histogram
	chatBlocked  map[string]uint64
}

// NewCollector creates an empty Collector ready to record gateway metrics.
func NewCollector() *Collector {
	return &Collector{
		grpcReqs:     make(map[grpcReqKey]uint64),
		grpcDuration: make(map[string]*histogram),
		publishDur:   make(map[publishKey]*histogram),
		chatBlocked:  make(map[string]uint64),
	}
}

// ObserveGRPC records one completed gRPC call with its method, status code and duration.
func (c *Collector) ObserveGRPC(method, statusCode string, dur time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.grpcReqs[grpcReqKey{method: method, status: statusCode}]++
	h, ok := c.grpcDuration[method]
	if !ok {
		h = newHistogram()
		c.grpcDuration[method] = h
	}
	h.observe(dur.Seconds())
}

// ObservePublish records broker publish duration grouped by low-cardinality channel pattern.
func (c *Collector) ObservePublish(channelPattern string, okResult bool, dur time.Duration) {
	res := "ok"
	if !okResult {
		res = "error"
	}
	key := publishKey{pattern: channelPattern, result: res}
	c.mu.Lock()
	defer c.mu.Unlock()
	h, ok := c.publishDur[key]
	if !ok {
		h = newHistogram()
		c.publishDur[key] = h
	}
	h.observe(dur.Seconds())
}

// IncChatBlocked increments the counter for rejected client chat messages by reason.
func (c *Collector) IncChatBlocked(reason string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.chatBlocked[reason]++
}

// ServeHTTP writes all collected metrics in Prometheus text exposition format (version 0.0.4).
func (c *Collector) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	var b strings.Builder

	c.mu.Lock()
	c.writeGRPCRequests(&b)
	c.writeGRPCDuration(&b)
	c.writePublishDuration(&b)
	c.writeChatBlocked(&b)
	c.mu.Unlock()

	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(b.String()))
}

func (c *Collector) writeGRPCRequests(b *strings.Builder) {
	b.WriteString("# HELP gateway_grpc_requests_total Total gRPC requests handled by the realtime gateway.\n")
	b.WriteString("# TYPE gateway_grpc_requests_total counter\n")
	keys := make([]grpcReqKey, 0, len(c.grpcReqs))
	for k := range c.grpcReqs {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].method != keys[j].method {
			return keys[i].method < keys[j].method
		}
		return keys[i].status < keys[j].status
	})
	for _, k := range keys {
		fmt.Fprintf(b, "gateway_grpc_requests_total{method=%q,status=%q} %d\n", k.method, k.status, c.grpcReqs[k])
	}
}

func (c *Collector) writeGRPCDuration(b *strings.Builder) {
	b.WriteString("# HELP gateway_grpc_request_duration_seconds gRPC request latency in seconds.\n")
	b.WriteString("# TYPE gateway_grpc_request_duration_seconds histogram\n")
	methods := make([]string, 0, len(c.grpcDuration))
	for m := range c.grpcDuration {
		methods = append(methods, m)
	}
	sort.Strings(methods)
	for _, m := range methods {
		h := c.grpcDuration[m]
		for i, bound := range defaultBuckets {
			fmt.Fprintf(b, "gateway_grpc_request_duration_seconds_bucket{method=%q,le=\"%g\"} %d\n", m, bound, h.counts[i])
		}
		fmt.Fprintf(b, "gateway_grpc_request_duration_seconds_bucket{method=%q,le=\"+Inf\"} %d\n", m, h.total)
		fmt.Fprintf(b, "gateway_grpc_request_duration_seconds_sum{method=%q} %g\n", m, h.sum)
		fmt.Fprintf(b, "gateway_grpc_request_duration_seconds_count{method=%q} %d\n", m, h.total)
	}
}

func (c *Collector) writePublishDuration(b *strings.Builder) {
	b.WriteString("# HELP gateway_publish_duration_seconds Broker publish latency in seconds.\n")
	b.WriteString("# TYPE gateway_publish_duration_seconds histogram\n")
	keys := make([]publishKey, 0, len(c.publishDur))
	for k := range c.publishDur {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].pattern != keys[j].pattern {
			return keys[i].pattern < keys[j].pattern
		}
		return keys[i].result < keys[j].result
	})
	for _, k := range keys {
		h := c.publishDur[k]
		for i, bound := range defaultBuckets {
			fmt.Fprintf(b, "gateway_publish_duration_seconds_bucket{channel_pattern=%q,result=%q,le=\"%g\"} %d\n", k.pattern, k.result, bound, h.counts[i])
		}
		fmt.Fprintf(b, "gateway_publish_duration_seconds_bucket{channel_pattern=%q,result=%q,le=\"+Inf\"} %d\n", k.pattern, k.result, h.total)
		fmt.Fprintf(b, "gateway_publish_duration_seconds_sum{channel_pattern=%q,result=%q} %g\n", k.pattern, k.result, h.sum)
		fmt.Fprintf(b, "gateway_publish_duration_seconds_count{channel_pattern=%q,result=%q} %d\n", k.pattern, k.result, h.total)
	}
}

func (c *Collector) writeChatBlocked(b *strings.Builder) {
	b.WriteString("# HELP gateway_chat_blocked_total Total client chat messages rejected by the gateway.\n")
	b.WriteString("# TYPE gateway_chat_blocked_total counter\n")
	reasons := make([]string, 0, len(c.chatBlocked))
	for r := range c.chatBlocked {
		reasons = append(reasons, r)
	}
	sort.Strings(reasons)
	for _, r := range reasons {
		fmt.Fprintf(b, "gateway_chat_blocked_total{reason=%q} %d\n", r, c.chatBlocked[r])
	}
}
