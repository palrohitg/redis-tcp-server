package handler

import (
	"bufio"
	"context"
	"log"
	"net"
	"redis-server-2/commands"
	"strings"

	"github.com/redis/go-redis/v9"
)

// Handler dispatches incoming TCP commands.
type Handler struct {
	ctx     context.Context
	rdb     *redis.Client
	limiter *commands.RateLimiter
}

// New creates a Handler with the given dependencies.
func New(ctx context.Context, rdb *redis.Client, limiter *commands.RateLimiter) *Handler {
	return &Handler{ctx: ctx, rdb: rdb, limiter: limiter}
}

// Handle manages the lifecycle of a single client connection.
func (h *Handler) Handle(conn net.Conn) {
	defer conn.Close()
	log.Printf("🔌 Client connected: %s", conn.RemoteAddr())

	reader := bufio.NewReader(conn)

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			log.Printf("❌ Client disconnected: %s", conn.RemoteAddr())
			return
		}

		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		response := h.dispatch(line)

		if _, writeErr := conn.Write([]byte(response)); writeErr != nil {
			log.Printf("⚠️ Write error to %s: %v", conn.RemoteAddr(), writeErr)
			return
		}
	}
}

// dispatch parses a raw command line and routes it to the correct handler.
func (h *Handler) dispatch(line string) string {
	parts := strings.SplitN(line, " ", 2)
	command := strings.ToUpper(parts[0])

	arg := ""
	if len(parts) > 1 {
		arg = strings.TrimSpace(parts[1])
	}

	switch command {
	case "PING":
		return commands.Ping(h.ctx, h.rdb)
	case "STATS":
		return commands.Stats(h.ctx, h.rdb)
	case "PATTERN":
		return commands.Pattern(h.ctx, h.rdb, arg)
	case "RLCONFIG":
		return h.limiter.Configure(arg)
	case "RATELIMIT":
		return h.limiter.Check(h.ctx, h.rdb, arg)
	case "RLSTATS":
		return h.limiter.Stats(h.ctx, h.rdb, arg)
	case "HASHQUERY":
		return commands.HashQuery(h.ctx, h.rdb, arg)
	case "HASHAGGREGATE":
		return commands.HashAggregate(h.ctx, h.rdb, arg)
	default:
		return "ERROR: Unknown command\n"
	}
}
