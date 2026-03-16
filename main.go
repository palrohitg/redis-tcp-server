package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"redis-server-2/commands"
	"redis-server-2/config"
	"redis-server-2/handler"
	"redis-server-2/server"
	"redis-server-2/store"
	"syscall"
)

func main() {
	cfg := config.Load()

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	// Connect to Redis.
	rdb, err := store.NewRedisClient(ctx, cfg.RedisAddr)
	if err != nil {
		log.Fatalf("❌ Failed to connect to Redis: %v", err)
	}
	log.Println("✅ Connected to Redis")
	defer rdb.Close()

	// Wire up dependencies.
	limiter := commands.NewRateLimiter(cfg.RateLimit, cfg.WindowSeconds)
	h := handler.New(ctx, rdb, limiter)
	srv := server.New(cfg.TCPPort, h)

	// Run until a signal is received.
	if err := srv.Run(ctx); err != nil {
		log.Fatalf("❌ Server error: %v", err)
	}

	log.Println("👋 Server stopped cleanly")
}
