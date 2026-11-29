// Package ratelimit is an in-memory token-bucket limiter keyed by string (device ID, IP, ...).
//
// It's per-process, which is fine for a single API instance. If the API is ever scaled out,
// swap it for a shared store behind the same Allow signature.
package ratelimit

import (
	"math"
	"sync"
	"time"

	"github.com/harshit3011/logicle/internal/clock"
)

type bucket struct {
	tokens float64
	last   time.Time
}

// Limiter allows Burst events immediately and refills at PerMinute tokens per minute.
type Limiter struct {
	mu        sync.Mutex
	perSecond float64
	burst     float64
	buckets   map[string]*bucket
	clock     clock.Clock
	lastSweep time.Time
}

// New returns a limiter. perMinute is the sustained rate; burst the bucket size.
func New(perMinute, burst int, c clock.Clock) *Limiter {
	if c == nil {
		c = clock.Real{}
	}
	return &Limiter{
		perSecond: float64(perMinute) / 60,
		burst:     float64(burst),
		buckets:   map[string]*bucket{},
		clock:     c,
		lastSweep: c.Now(),
	}
}

// Allow consumes one token for key. When denied, retryAfter is how long until a token is available.
func (l *Limiter) Allow(key string) (ok bool, retryAfter time.Duration) {
	now := l.clock.Now()
	l.mu.Lock()
	defer l.mu.Unlock()
	l.sweep(now)

	b, found := l.buckets[key]
	if !found {
		b = &bucket{tokens: l.burst, last: now}
		l.buckets[key] = b
	}
	if elapsed := now.Sub(b.last).Seconds(); elapsed > 0 {
		b.tokens = math.Min(l.burst, b.tokens+elapsed*l.perSecond)
	}
	b.last = now
	if b.tokens >= 1 {
		b.tokens--
		return true, 0
	}
	wait := (1 - b.tokens) / l.perSecond
	return false, time.Duration(math.Ceil(wait)) * time.Second
}

// sweep drops buckets that would be full again, so memory stays bounded by active keys.
func (l *Limiter) sweep(now time.Time) {
	if now.Sub(l.lastSweep) < time.Minute {
		return
	}
	l.lastSweep = now
	refill := time.Duration(l.burst / l.perSecond * float64(time.Second))
	for k, b := range l.buckets {
		if now.Sub(b.last) > refill {
			delete(l.buckets, k)
		}
	}
}

// Len is the number of tracked keys (for tests and metrics).
func (l *Limiter) Len() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.buckets)
}
