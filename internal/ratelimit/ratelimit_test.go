package ratelimit

import (
	"testing"
	"time"

	"github.com/harshit3011/logicle/internal/clock"
)

func TestBurstThenRefill(t *testing.T) {
	c := clock.NewFake(time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC))
	l := New(6, 3, c) // 1 token / 10s, burst 3
	for i := range 3 {
		if ok, _ := l.Allow("dev"); !ok {
			t.Fatalf("request %d within burst denied", i)
		}
	}
	ok, retry := l.Allow("dev")
	if ok || retry != 10*time.Second {
		t.Fatalf("4th request: ok=%v retry=%v, want denied with 10s", ok, retry)
	}
	c.Advance(5 * time.Second)
	if ok, retry := l.Allow("dev"); ok || retry != 5*time.Second {
		t.Fatalf("after 5s: ok=%v retry=%v, want denied with 5s", ok, retry)
	}
	c.Advance(5 * time.Second)
	if ok, _ := l.Allow("dev"); !ok {
		t.Fatal("after 10s a token should be available")
	}
	if ok, _ := l.Allow("dev"); ok {
		t.Fatal("only one token should have refilled")
	}
	c.Advance(time.Hour)
	for range 3 {
		if ok, _ := l.Allow("dev"); !ok {
			t.Fatal("refill must cap at burst, and burst must be available again")
		}
	}
	if ok, _ := l.Allow("dev"); ok {
		t.Fatal("refill exceeded burst")
	}
}

func TestKeysAreIndependent(t *testing.T) {
	c := clock.NewFake(time.Unix(0, 0))
	l := New(1, 1, c)
	if ok, _ := l.Allow("a"); !ok {
		t.Fatal("a denied")
	}
	if ok, _ := l.Allow("a"); ok {
		t.Fatal("a should be limited")
	}
	if ok, _ := l.Allow("b"); !ok {
		t.Fatal("b must not share a's bucket")
	}
}

func TestSweepDropsIdleBuckets(t *testing.T) {
	c := clock.NewFake(time.Unix(0, 0))
	l := New(60, 5, c)
	for _, k := range []string{"a", "b", "c"} {
		l.Allow(k)
	}
	if l.Len() != 3 {
		t.Fatalf("len = %d", l.Len())
	}
	c.Advance(2 * time.Minute)
	l.Allow("d")
	if l.Len() != 1 {
		t.Fatalf("idle buckets should be swept, len = %d", l.Len())
	}
}
