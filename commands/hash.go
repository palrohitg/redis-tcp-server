package commands

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/redis/go-redis/v9"
)

// HashQuery filters hash records by field predicate over session keys.
func HashQuery(ctx context.Context, rdb *redis.Client, arg string) string {
	parts := strings.Fields(arg)
	if len(parts) < 3 {
		return "ERROR: Invalid arguments\n"
	}

	field := parts[0]
	operator := parts[1]
	value := strings.Join(parts[2:], " ")

	var cursor uint64
	matches := []string{}
	totalCount := 0

	for {
		keys, nextCursor, err := rdb.Scan(ctx, cursor, "bs:user:session:*", 100).Result()
		if err != nil {
			return "ERROR: Redis failure\n"
		}

		for _, key := range keys {
			val, err := rdb.HGet(ctx, key, field).Result()
			if err != nil {
				continue
			}

			if compare(val, operator, value) {
				totalCount++
				if len(matches) < 100 {
					matches = append(matches, fmt.Sprintf("%s|%s:%s", key, field, val))
				}
			}
		}

		cursor = nextCursor
		if cursor == 0 {
			break
		}
	}

	var result strings.Builder
	for _, m := range matches {
		result.WriteString(m + "\n")
	}

	result.WriteString(fmt.Sprintf("COUNT:%d\nEND\n", totalCount))
	return result.String()
}

// HashAggregate computes aggregate values for a numeric field across session keys.
func HashAggregate(ctx context.Context, rdb *redis.Client, arg string) string {
	parts := strings.Fields(arg)
	if len(parts) != 2 {
		return "ERROR: Invalid arguments\n"
	}

	field := parts[0]
	op := strings.ToUpper(parts[1])

	var cursor uint64
	count := 0
	values := make([]float64, 0, 128)

	for {
		keys, nextCursor, err := rdb.Scan(ctx, cursor, "bs:user:session:*", 100).Result()
		if err != nil {
			return "ERROR: Redis failure\n"
		}

		for _, key := range keys {
			val, err := rdb.HGet(ctx, key, field).Result()
			if err != nil {
				continue
			}

			num, err := strconv.ParseFloat(val, 64)
			if err != nil {
				continue
			}

			values = append(values, num)
			count++
		}

		cursor = nextCursor
		if cursor == 0 {
			break
		}
	}

	result := computeAggregate(values, op)
	return fmt.Sprintf("RESULT:%v\nCOUNT:%d\nEND\n", result, count)
}

func compare(val, op, target string) bool {
	switch op {
	case "=":
		return val == target
	case "!=":
		return val != target
	case "CONTAINS":
		return strings.Contains(val, target)
	case ">", "<", ">=", "<=":
		v1, err1 := strconv.ParseFloat(val, 64)
		v2, err2 := strconv.ParseFloat(target, 64)
		if err1 != nil || err2 != nil {
			return false
		}

		switch op {
		case ">":
			return v1 > v2
		case "<":
			return v1 < v2
		case ">=":
			return v1 >= v2
		case "<=":
			return v1 <= v2
		}
	}

	return false
}

func computeAggregate(values []float64, op string) float64 {
	if len(values) == 0 {
		return 0
	}

	switch op {
	case "SUM":
		sum := 0.0
		for _, v := range values {
			sum += v
		}
		return sum
	case "AVG":
		sum := 0.0
		for _, v := range values {
			sum += v
		}
		return sum / float64(len(values))
	case "MIN":
		min := values[0]
		for _, v := range values {
			if v < min {
				min = v
			}
		}
		return min
	case "MAX":
		max := values[0]
		for _, v := range values {
			if v > max {
				max = v
			}
		}
		return max
	case "COUNT":
		return float64(len(values))
	}

	return 0
}
