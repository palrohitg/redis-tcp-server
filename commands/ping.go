package commands

import (
	"context"

	"github.com/redis/go-redis/v9"
)

// Ping verifies Redis connectivity and returns protocol response text.
func Ping(ctx context.Context, rdb *redis.Client) string {
	if err := rdb.Ping(ctx).Err(); err != nil {
		return "ERROR: Redis unavailable\n"
	}
	return "PONG\n"
}
