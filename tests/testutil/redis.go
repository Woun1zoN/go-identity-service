package testutil

import (
	"context"
	"fmt"
	"log"
	"testing"
	"time"

	testredis "github.com/testcontainers/testcontainers-go/modules/redis"
)

func StartRedis(ctx context.Context) (*testredis.RedisContainer, string, func(), error) {
	container, err := testredis.Run(ctx, "redis:8-alpine")
	if err != nil {
		return nil, "", nil, fmt.Errorf("failed to start redis container: %v", err)
	}

	cleanup := func() {
		termCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := container.Terminate(termCtx); err != nil {
			log.Printf("failed to terminate container: %v", err)
		}
	}

	addr, err := container.Endpoint(ctx, "")
	if err != nil {
		cleanup()
		return nil, "", nil, fmt.Errorf("failed to get redis addr: %v", err)
	}

	return container, addr, cleanup, nil
}

func SetupRedis(ctx context.Context, t *testing.T) (*testredis.RedisContainer, string) {
	t.Helper()

	container, addr, cleanup, err := StartRedis(ctx)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(cleanup)

	return container, addr
}
