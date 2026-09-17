package middleware

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// counter is the storage backend for per-org rate limit counts.
// Implementations must be safe for concurrent use.
//
// allow increments the counter for orgID within the current fixed window
// (one-minute granularity keyed by orgID+minute) and reports whether the
// request is permitted. It returns the remaining capacity and the Unix
// timestamp at which the current window expires.
type counter interface {
	allow(orgID string, rpm int) (ok bool, remaining int, resetAt time.Time)
}

// redisCounter is the production implementation. It uses a single Lua
// script to atomically INCR the key and set its TTL on first touch —
// eliminating the INCR/EXPIRE race that would occur with two separate
// commands.
type redisCounter struct {
	client *redis.Client
}

// incrScript atomically increments a key and, on the very first increment,
// sets a 60-second TTL. Returns the new count.
var incrScript = redis.NewScript(`
local n = redis.call("INCR", KEYS[1])
if n == 1 then
  redis.call("EXPIRE", KEYS[1], 60)
end
return n
`)

func (rc *redisCounter) allow(orgID string, rpm int) (bool, int, time.Time) {
	now := time.Now()
	windowKey := fmt.Sprintf("rl:%s:%d", orgID, now.Unix()/60)
	resetAt := time.Unix((now.Unix()/60+1)*60, 0)

	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	val, err := incrScript.Run(ctx, rc.client, []string{windowKey}).Int64()
	if err != nil {
		// On Redis failure, fail open: allow the request and report full
		// remaining capacity so callers are not impacted by a Redis outage.
		return true, rpm, resetAt
	}

	count := int(val)
	if count > rpm {
		return false, 0, resetAt
	}
	return true, rpm - count, resetAt
}

// memCounter is the in-process fallback used in unit tests that do not
// spin up Redis. It matches the old sync.Map behaviour exactly.
type memCounter struct {
	mu      sync.Mutex
	buckets sync.Map
}

type memBucket struct {
	mu        sync.Mutex
	count     int
	windowEnd time.Time
}

func (mc *memCounter) allow(orgID string, rpm int) (bool, int, time.Time) {
	now := time.Now()
	v, _ := mc.buckets.LoadOrStore(orgID, &memBucket{})
	b := v.(*memBucket)

	b.mu.Lock()
	defer b.mu.Unlock()

	if now.After(b.windowEnd) {
		b.count = 0
		b.windowEnd = now.Add(time.Minute)
	}

	resetAt := b.windowEnd
	if b.count >= rpm {
		return false, 0, resetAt
	}
	b.count++
	return true, rpm - b.count, resetAt
}

// RateLimit returns a chi-compatible middleware that enforces a per-org
// fixed-window rate limit (one-minute window, limit set by rpm) backed
// by a shared Redis counter. It must run after RequireAPIKey — it reads
// OrgID from context via APIKeyFromContext. Every response receives
// X-RateLimit-* headers; requests over the limit receive 429 with
// Retry-After.
func RateLimit(rpm int, rdb *redis.Client) func(http.Handler) http.Handler {
	return RateLimitWithCounter(rpm, &redisCounter{client: rdb})
}

// RateLimitMem returns a RateLimit middleware backed by an in-process
// counter. Intended for unit tests that do not spin up Redis; do not use
// in production.
func RateLimitMem(rpm int) func(http.Handler) http.Handler {
	return RateLimitWithCounter(rpm, NewMemCounter())
}

// NewMemCounter returns an in-process counter for use in tests.
func NewMemCounter() counter {
	return &memCounter{}
}

// RateLimitWithCounter returns a RateLimit middleware backed by the given
// counter. Exported so tests can inject a shared counter to simulate
// multiple instances sharing one Redis. The effective rpm per request is
// the per-org override stored by RequireAPIKey (if present) or defaultRPM.
func RateLimitWithCounter(defaultRPM int, c counter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key, ok := APIKeyFromContext(r.Context())
			if !ok {
				http.Error(w, `{"error":{"code":"internal","message":"rate limiter requires API key middleware"}}`, http.StatusInternalServerError)
				return
			}

			rpm := OrgRPMFromContext(r.Context(), defaultRPM)
			allowed, remaining, resetAt := c.allow(key.OrgID, rpm)

			w.Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", rpm))
			w.Header().Set("X-RateLimit-Remaining", fmt.Sprintf("%d", remaining))
			w.Header().Set("X-RateLimit-Reset", fmt.Sprintf("%d", resetAt.Unix()))

			if !allowed {
				retryAfter := int(time.Until(resetAt).Seconds()) + 1
				if retryAfter < 1 {
					retryAfter = 1
				}
				w.Header().Set("Retry-After", fmt.Sprintf("%d", retryAfter))
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusTooManyRequests)
				json.NewEncoder(w).Encode(map[string]any{
					"error": map[string]string{
						"code":    "rate_limited",
						"message": "too many requests — retry after the Retry-After interval",
					},
				})
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
