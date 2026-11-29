package auth

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"
	"time"
)

func TestMemoryLimiterBlocksAndReopens(t *testing.T) {
	clock := &fakeClock{now: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	l := NewMemoryLimiterWithClock(3, time.Minute, clock.Now)
	for i := 0; i < 3; i++ {
		if !l.Allow("a") {
			t.Fatalf("tentativa %d barrada antes do limite", i+1)
		}
	}
	if l.Allow("a") {
		t.Fatal("quarta tentativa passou")
	}
	if !l.Allow("b") {
		t.Fatal("outra chave foi afetada")
	}
	clock.now = clock.now.Add(time.Minute)
	if !l.Allow("a") {
		t.Fatal("janela não reabriu")
	}
}

func TestMemoryLimiterDropsIdleKeys(t *testing.T) {
	clock := &fakeClock{now: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	l := NewMemoryLimiterWithClock(2, time.Minute, clock.Now)
	l.Allow("a")
	clock.now = clock.now.Add(2 * time.Minute)
	l.Allow("b")
	if _, ok := l.buckets["a"]; ok {
		t.Error("chave ociosa não foi descartada")
	}
}

func TestClientIPTrustsForwardedForOnlyFromTrustedPeers(t *testing.T) {
	req := func(remote, xff string) *http.Request {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = remote
		if xff != "" {
			r.Header.Set("X-Forwarded-For", xff)
		}
		return r
	}
	trusted := LoopbackProxies()
	if got := ClientIP(req("127.0.0.1:5000", "203.0.113.9"), trusted); got != "203.0.113.9" {
		t.Errorf("proxy confiável: %s", got)
	}
	if got := ClientIP(req("127.0.0.1:5000", "6.6.6.6, 203.0.113.9, 127.0.0.1"), trusted); got != "203.0.113.9" {
		t.Errorf("cadeia: %s; want o último não confiável", got)
	}
	if got := ClientIP(req("198.51.100.7:5000", "203.0.113.9"), trusted); got != "198.51.100.7" {
		t.Errorf("peer não confiável: %s; want o peer", got)
	}
	if got := ClientIP(req("198.51.100.7:5000", "203.0.113.9"), nil); got != "198.51.100.7" {
		t.Errorf("sem lista: %s", got)
	}
	if got := ClientIP(req("127.0.0.1:5000", ""), trusted); got != "127.0.0.1" {
		t.Errorf("sem header: %s", got)
	}
	_ = netip.Prefix{}
}
