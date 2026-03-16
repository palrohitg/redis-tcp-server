package commands

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

// Stats returns total key count in Redis DB.
func Stats(ctx context.Context, rdb *redis.Client) string {
	count, err := rdb.DBSize(ctx).Result()
	if err != nil {
		return "ERROR: Redis failure\n"
	}
	return fmt.Sprintf("TOTAL_KEYS:%d\n", count)
}

// Pattern counts keys matching the supplied prefix.
func Pattern(ctx context.Context, rdb *redis.Client, arg string) string {
	if arg == "" {
		return "ERROR: Missing prefix\n"
	}

	count, err := countKeysWithPrefix(ctx, rdb, arg)
	if err != nil {
		return "ERROR: Redis failure\n"
	}

	return fmt.Sprintf("COUNT:%d\n", count)
}

// countKeysWithPrefix scans keys safely in production-sized Redis instances.
func countKeysWithPrefix(ctx context.Context, rdb *redis.Client, prefix string) (int, error) {
	var cursor uint64
	count := 0

	for {
		keys, nextCursor, err := rdb.Scan(ctx, cursor, prefix+"*", 100).Result()
		if err != nil {
			return 0, err
		}

		count += len(keys)
		cursor = nextCursor

		if cursor == 0 {
			break
		}
	}

	return count, nil
}
