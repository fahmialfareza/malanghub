package cache

import (
	"context"
	"testing"
	"time"
)

func TestIncrCountsLocallyWithoutRedis(t *testing.T) {
	if client != nil {
		t.Skip("Redis connected")
	}
	ctx := context.Background()
	for want := int64(1); want <= 3; want++ {
		n, err := Incr(ctx, "test:local:a", time.Hour)
		if err != nil || n != want {
			t.Fatalf("Incr = %d, %v; want %d", n, err, want)
		}
	}
	if n, _ := Incr(ctx, "test:local:b", time.Hour); n != 1 {
		t.Fatalf("separate key = %d, want 1", n)
	}
}

func TestLocalCounterExpires(t *testing.T) {
	localIncr("test:local:exp", time.Millisecond)
	time.Sleep(5 * time.Millisecond)
	if n := localIncr("test:local:exp", time.Millisecond); n != 1 {
		t.Fatalf("after expiry = %d, want 1", n)
	}
}
