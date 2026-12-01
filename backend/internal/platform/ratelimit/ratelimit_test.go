package ratelimit

import (
	"testing"
	"time"
)

func newClocked(limit int, window time.Duration) (*Limiter, *time.Time) {
	t := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	l := New(limit, window)
	l.now = func() time.Time { return t }
	return l, &t
}

func TestAllowUpToLimitThenBlock(t *testing.T) {
	l, _ := newClocked(3, time.Minute)
	for i := 0; i < 3; i++ {
		if ok, _ := l.Allow("a"); !ok {
			t.Fatalf("attempt %d should be allowed", i+1)
		}
	}
	ok, wait := l.Allow("a")
	if ok || wait <= 0 || wait > time.Minute {
		t.Fatalf("4th attempt: ok=%v wait=%v", ok, wait)
	}
}

func TestKeysAreIndependent(t *testing.T) {
	l, _ := newClocked(1, time.Minute)
	l.Allow("a")
	if ok, _ := l.Allow("b"); !ok {
		t.Fatal("key b must not be affected by key a")
	}
}

func TestWindowExpiresAndResets(t *testing.T) {
	l, now := newClocked(1, time.Minute)
	l.Allow("a")
	if ok, _ := l.Allow("a"); ok {
		t.Fatal("second attempt in window must be blocked")
	}
	*now = now.Add(time.Minute)
	if ok, _ := l.Allow("a"); !ok {
		t.Fatal("window elapsed: attempt must be allowed again")
	}
	l.Reset("a")
	if ok, _ := l.Allow("a"); !ok {
		t.Fatal("after Reset the key must be allowed")
	}
}

func TestSweepRemovesExpired(t *testing.T) {
	l, now := newClocked(1, time.Minute)
	l.Allow("old")
	*now = now.Add(2 * time.Minute)
	l.Allow("new")
	if _, ok := l.hits["old"]; ok {
		t.Fatal("expired entry should have been swept")
	}
}
