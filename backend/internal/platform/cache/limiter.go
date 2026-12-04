package cache

import (
	"context"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

var fixedWindowScript = redis.NewScript(`
local current = redis.call("INCR", KEYS[1])
if current == 1 then
  redis.call("PEXPIRE", KEYS[1], ARGV[1])
end
local ttl = redis.call("PTTL", KEYS[1])
return {current, ttl}
`)

type Decision struct {
	Allowed    bool
	Count      int64
	RetryAfter time.Duration
}

func (c *Cache) Hit(ctx context.Context, key string, limit int64, window time.Duration) (Decision, error) {
	result, err := fixedWindowScript.Run(ctx, c.client, []string{"rl:" + key}, window.Milliseconds()).Int64Slice()
	if err != nil {
		return Decision{}, err
	}
	count, ttl := result[0], time.Duration(result[1])*time.Millisecond
	decision := Decision{Allowed: limit <= 0 || count <= limit, Count: count}
	if !decision.Allowed {
		decision.RetryAfter = max(ttl, time.Second)
	}
	return decision, nil
}

func (c *Cache) Count(ctx context.Context, key string) (int64, time.Duration, error) {
	pipe := c.client.Pipeline()
	get := pipe.Get(ctx, "rl:"+key)
	ttl := pipe.PTTL(ctx, "rl:"+key)
	if _, err := pipe.Exec(ctx); err != nil && !errors.Is(err, redis.Nil) {
		return 0, 0, err
	}
	count, err := get.Int64()
	if errors.Is(err, redis.Nil) {
		return 0, 0, nil
	}
	if err != nil {
		return 0, 0, err
	}
	return count, ttl.Val(), nil
}

func (c *Cache) Reset(ctx context.Context, keys ...string) error {
	prefixed := make([]string, len(keys))
	for i, key := range keys {
		prefixed[i] = "rl:" + key
	}
	return c.Delete(ctx, prefixed...)
}
