// Package ratelimit provides a small in-memory fixed-window rate limiter.
//
// It is deliberately dependency-free. State is per process, so with several
// API replicas the effective limit is limit × replicas; move to Redis if the
// API is ever scaled out.
package ratelimit

import (
	"sync"
	"time"
)

type entry struct {
	count   int
	resetAt time.Time
}

// Limiter allows at most `limit` events per key per `window`.
type Limiter struct {
	mu      sync.Mutex
	limit   int
	window  time.Duration
	now     func() time.Time
	hits    map[string]*entry
	sweepAt time.Time
}

// New creates a limiter.
func New(limit int, window time.Duration) *Limiter {
	return &Limiter{limit: limit, window: window, now: time.Now, hits: map[string]*entry{}}
}

// Allow records one event for key. It returns false (and how long to wait)
// when the key has already used up its quota in the current window.
func (l *Limiter) Allow(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	l.sweep(now)
	e := l.hits[key]
	if e == nil || !now.Before(e.resetAt) {
		e = &entry{resetAt: now.Add(l.window)}
		l.hits[key] = e
	}
	if e.count >= l.limit {
		return false, e.resetAt.Sub(now)
	}
	e.count++
	return true, 0
}

// Reset forgets a key (used after a successful login).
func (l *Limiter) Reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.hits, key)
}

// sweep drops expired entries at most once per window so memory stays bounded.
func (l *Limiter) sweep(now time.Time) {
	if now.Before(l.sweepAt) {
		return
	}
	for k, e := range l.hits {
		if !now.Before(e.resetAt) {
			delete(l.hits, k)
		}
	}
	l.sweepAt = now.Add(l.window)
}
