package commands

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

// RateLimiter holds in-memory runtime config for per-identifier limits.
type RateLimiter struct {
	rateLimit     int
	windowSeconds int
}

// NewRateLimiter initializes limiter settings.
func NewRateLimiter(rateLimit, windowSeconds int) *RateLimiter {
	return &RateLimiter{rateLimit: rateLimit, windowSeconds: windowSeconds}
}

// Configure updates limiter settings from "<limit> <windowSeconds>" args.
func (rl *RateLimiter) Configure(arg string) string {
	parts := strings.Fields(arg)
	if len(parts) != 2 {
		return "ERROR: Invalid arguments\n"
	}

	limit, err1 := strconv.Atoi(parts[0])
	window, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil || limit <= 0 || window <= 0 {
		return "ERROR: Invalid values\n"
	}

	rl.rateLimit = limit
	rl.windowSeconds = window
	return "OK\n"
}

// Check applies sliding-window rate limiting for a given identifier.
func (rl *RateLimiter) Check(ctx context.Context, rdb *redis.Client, arg string) string {
	parts := strings.Fields(arg)
	if len(parts) < 1 {
		return "ERROR: Missing identifier\n"
	}

	identifier := parts[0]
	key := "rl:" + identifier

	now := time.Now().Unix()
	windowStart := now - int64(rl.windowSeconds)

	if err := rdb.ZRemRangeByScore(ctx, key, "0", fmt.Sprintf("%d", windowStart)).Err(); err != nil {
		return "ERROR: Redis failure\n"
	}

	count, err := rdb.ZCard(ctx, key).Result()
	if err != nil {
		return "ERROR: Redis failure\n"
	}

	if int(count) >= rl.rateLimit {
		return "THROTTLED\n"
	}

	if err := rdb.ZAdd(ctx, key, redis.Z{
		Score:  float64(now),
		Member: fmt.Sprintf("%d", now),
	}).Err(); err != nil {
		return "ERROR: Redis failure\n"
	}

	rdb.Expire(ctx, key, time.Duration(rl.windowSeconds)*time.Second)
	return "ALLOWED\n"
}

// Stats returns remaining request capacity in current window for an identifier.
func (rl *RateLimiter) Stats(ctx context.Context, rdb *redis.Client, arg string) string {
	if strings.TrimSpace(arg) == "" {
		return "ERROR: Missing identifier\n"
	}

	key := "rl:" + strings.TrimSpace(arg)

	now := time.Now().Unix()
	windowStart := now - int64(rl.windowSeconds)

	rdb.ZRemRangeByScore(ctx, key, "0", fmt.Sprintf("%d", windowStart))

	count, err := rdb.ZCard(ctx, key).Result()
	if err != nil {
		return "ERROR: Redis failure\n"
	}

	remaining := rl.rateLimit - int(count)
	if remaining < 0 {
		remaining = 0
	}

	return fmt.Sprintf("REMAINING:%d\n", remaining)
}
