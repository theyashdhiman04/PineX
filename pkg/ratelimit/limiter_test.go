package ratelimit

import (
	"testing"
	"time"
)

func TestLimiter_TokenBucket(t *testing.T) {
	l := New(1, 2)
	key := "k"

	if !l.Allow(key) {
		t.Fatalf("first should allow")
	}
	if !l.Allow(key) {
		t.Fatalf("second should allow (burst)")
	}
	if l.Allow(key) {
		t.Fatalf("third should deny (exhausted)")
	}

	time.Sleep(1100 * time.Millisecond)
	if !l.Allow(key) {
		t.Fatalf("after refill should allow")
	}
}
