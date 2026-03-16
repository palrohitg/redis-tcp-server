
# Redis TCP Command Server

A clean, modular Go TCP server backed by Redis.

This project exposes a lightweight command protocol over TCP for:
- health checks
- Redis key stats
- pattern-based key counting
- sliding-window rate limiting
- hash querying and aggregation

It is designed as a small, production-friendly service with package-based structure and graceful shutdown support.

## Features

- TCP command server on configurable port
- Redis connection health check on startup
- Runtime-configurable rate limiter
- Redis SCAN-based operations (safer than KEYS for larger datasets)
- Hash query filtering with operators (=, !=, CONTAINS, >, <, >=, <=)
- Hash aggregate functions (SUM, AVG, MIN, MAX, COUNT)
- Clean package structure for maintainability

## Project Structure

```text
.
├── commands/
│   ├── hash.go
│   ├── ping.go
│   ├── ratelimit.go
│   └── stats.go
├── config/
│   └── config.go
├── handler/
│   └── handler.go
├── server/
│   └── server.go
├── store/
│   └── redis.go
├── go.mod
└── main.go
```

## Requirements

- Go 1.25+
- Redis 6+

## Quick Start

### 1) Start Redis

If you already have Redis installed:

```bash
redis-server
```

Or with Docker:

```bash
docker run --name redis-dev -p 6379:6379 -d redis:7
```

If you want to start Redis with your dump file in the current directory:

```bash
redis-server --dir . --dbfilename dump.rdb
```

### 2) Run the server

From project root:

```bash
go run main.go
```

Expected startup logs include:
- Connected to Redis
- TCP Server running on :9736

### 3) Connect with netcat

Open another terminal:

```bash
nc localhost 9736
```

Then type commands and press Enter.

## Configuration

Environment variables:

| Variable | Default | Description |
|---|---|---|
| REDIS_ADDR | localhost:6379 | Redis host:port |
| TCP_PORT | 9736 | TCP command server port |
| RATE_LIMIT | 100 | Default allowed requests per window |
| WINDOW_SECONDS | 60 | Default rate-limit window in seconds |

Example:

```bash
REDIS_ADDR=localhost:6379 TCP_PORT=9736 RATE_LIMIT=50 WINDOW_SECONDS=30 go run main.go
```

## Command Reference

All responses end with a newline. Some multi-line responses end with END.

### Core

| Command | Example | Response |
|---|---|---|
| PING | PING | PONG |
| STATS | STATS | TOTAL_KEYS:<n> |
| PATTERN | PATTERN user: | COUNT:<n> |

### Rate Limiting

| Command | Example | Response |
|---|---|---|
| RLCONFIG <limit> <windowSeconds> | RLCONFIG 5 10 | OK or ERROR |
| RATELIMIT <identifier> | RATELIMIT user-42 | ALLOWED or THROTTLED |
| RLSTATS <identifier> | RLSTATS user-42 | REMAINING:<n> |

Notes:
- RLCONFIG updates in-memory limiter settings while the process is running.
- Rate-limit keys are stored as Redis sorted sets under prefix rl:.

### Hash Query

The server scans keys matching:

```text
bs:user:session:*
```

| Command | Example | Response |
|---|---|---|
| HASHQUERY <field> <op> <value> | HASHQUERY age >= 21 | key|field:value lines + COUNT:<n> + END |

Supported operators:
- =
- !=
- CONTAINS
- >
- <
- >=
- <=

### Hash Aggregate

| Command | Example | Response |
|---|---|---|
| HASHAGGREGATE <field> <op> | HASHAGGREGATE latency AVG | RESULT:<v> + COUNT:<n> + END |

Supported aggregate ops:
- SUM
- AVG
- MIN
- MAX
- COUNT

## Usage Examples

After connecting with netcat:

```text
PING
STATS
PATTERN rl:
RLCONFIG 2 5
RATELIMIT client-a
RATELIMIT client-a
RATELIMIT client-a
RLSTATS client-a
```

Expected flow for the rate-limit sample:
- first two RATELIMIT calls: ALLOWED
- third RATELIMIT call within 5s window: THROTTLED
- RLSTATS shows remaining capacity

## Seed Data for Hash Commands

You can create sample Redis hashes for testing:

```bash
redis-cli HSET bs:user:session:1001 age 22 city delhi latency 120
redis-cli HSET bs:user:session:1002 age 18 city mumbai latency 90
redis-cli HSET bs:user:session:1003 age 35 city delhi latency 200
```

Then in netcat:

```text
HASHQUERY city = delhi
HASHQUERY age >= 21
HASHAGGREGATE latency AVG
HASHAGGREGATE age MAX
```

## Build and Verify

```bash
gofmt -w .
go build ./...
```

## Troubleshooting

### Connection refused in netcat

- Ensure Redis is running.
- Ensure server is running with go run main.go.
- Ensure TCP_PORT matches the port you use in nc.

### Redis unavailable

- Verify REDIS_ADDR is correct.
- Check Redis logs and port binding.

### Empty hash query results

- Ensure keys follow pattern bs:user:session:*.
- Ensure queried field exists on those hashes.

## License

Add your preferred license (MIT/Apache-2.0/etc.) before publishing.

