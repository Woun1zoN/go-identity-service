package middleware_test

import (
	"context"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/Woun1zoN/go-identity-service/internal/middleware"
	"github.com/Woun1zoN/go-identity-service/tests/testutil"
)

func TestAllowRequest(t *testing.T) {
	ctx := context.Background()

	_, redisAddr := testutil.SetupRedis(ctx, t)
	fakeNow := int64(1_000_000)

	rdb := redis.NewClient(&redis.Options{
		Addr: redisAddr,
	})
	defer rdb.Close()

	userID := "127.0.0.1"
	limit := 2
	window := time.Minute

	ok, err := middleware.AllowRequest(ctx, rdb, userID, limit, window, func() int64 { return fakeNow + 1 })
	if err != nil || !ok {
		t.Fatal("expected first request to pass")
	}

	ok, err = middleware.AllowRequest(ctx, rdb, userID, limit, window, func() int64 { return fakeNow + 2 })
	if err != nil {
		t.Fatal("unexpected error:", err)
	}
	if !ok {
		t.Fatal("expected second request to pass")
	}

	ok, err = middleware.AllowRequest(ctx, rdb, userID, limit, window, func() int64 { return fakeNow + 3 })
	if err != nil {
		t.Fatal("unexpected error:", err)
	}
	if ok {
		t.Fatalf("expected third request to be blocked")
	}

	ok, err = middleware.AllowRequest(ctx, rdb, userID, limit, window, func() int64 { return fakeNow + int64(window.Seconds()) + 4 })
	if err != nil {
		t.Fatal("unexpected error:", err)
	}
	if !ok {
		t.Fatal("expected request after window to pass")
	}
}
