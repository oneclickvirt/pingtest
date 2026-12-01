package pt

import (
	"context"
	"testing"
	"time"
)

func TestRunICMPProbesPreservesOrderAndMetrics(t *testing.T) {
	targets := []ICMPTarget{{ID: "a", Host: "a.test"}, {ID: "b", Host: "b.test"}}
	results := RunICMPProbes(context.Background(), targets, ICMPProbeConfig{
		Count: 3, Concurrency: 2,
		Probe: func(_ context.Context, target ICMPTarget, count int, _ time.Duration) ICMPResult {
			return ICMPResult{Target: target, Status: "ok", Sent: count, Received: count, P50: time.Millisecond, P95: 2 * time.Millisecond}
		},
	})
	if len(results) != 2 || results[0].Target.ID != "a" || results[1].Target.ID != "b" || results[0].P95 != 2*time.Millisecond {
		t.Fatalf("unexpected ICMP results: %+v", results)
	}
}

func TestRunICMPProbesHonorsCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	called := false
	results := RunICMPProbes(ctx, []ICMPTarget{{ID: "a", Host: "a.test"}}, ICMPProbeConfig{Count: 3, Probe: func(context.Context, ICMPTarget, int, time.Duration) ICMPResult {
		called = true
		return ICMPResult{Status: "unexpected"}
	}})
	if called {
		t.Fatal("probe was called after context cancellation")
	}
	if len(results) != 1 || results[0].Status != "canceled" || results[0].Sent != 3 || results[0].LossPercent != 100 || results[0].Error != context.Canceled.Error() {
		t.Fatalf("unexpected canceled ICMP results: %+v", results)
	}
}

func TestDurationPercentile(t *testing.T) {
	values := []time.Duration{time.Millisecond, 2 * time.Millisecond, 4 * time.Millisecond}
	if got := durationPercentile(values, .50); got != 2*time.Millisecond {
		t.Fatalf("p50 = %s", got)
	}
	if got := durationPercentile(values, .95); got != 3800*time.Microsecond {
		t.Fatalf("p95 = %s", got)
	}
}

func TestIPv6ProbeRejectsIPv4LiteralBeforeSending(t *testing.T) {
	target := ICMPTarget{Host: "127.0.0.1", IPVersion: "ipv6"}
	result := probeICMPTarget(context.Background(), target, 1, time.Second)
	if result.Status != "unavailable" || result.Received != 0 || result.Error == "" {
		t.Fatalf("IPv6 probe accepted IPv4 target: %+v", result)
	}
}
