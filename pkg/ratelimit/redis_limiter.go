package ratelimit

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisLimiter struct {
	rdb   *redis.Client
	rate  float64
	burst float64
	keyNS string
}

func NewRedisLimiter(rdb *redis.Client, rate float64, burst int, keyNS string) *RedisLimiter {
	if rate <= 0 {
		rate = 5
	}
	if burst <= 0 {
		burst = 10
	}
	if keyNS == "" {
		keyNS = "rl:"
	}
	return &RedisLimiter{rdb: rdb, rate: rate, burst: float64(burst), keyNS: keyNS}
}

var luaTokenBucket = redis.NewScript(`
-- KEYS[1] = tokens key
-- KEYS[2] = ts key
-- ARGV[1] = rate (tokens per second)
-- ARGV[2] = burst (capacity)
-- ARGV[3] = now (ms)
local tokens_key = KEYS[1]
local ts_key = KEYS[2]
local rate = tonumber(ARGV[1])
local burst = tonumber(ARGV[2])
local now = tonumber(ARGV[3])

local tokens = tonumber(redis.call('GET', tokens_key))
if not tokens then tokens = burst end
local ts = tonumber(redis.call('GET', ts_key))
if not ts then ts = now end

local delta = (now - ts) / 1000.0
tokens = math.min(burst, tokens + delta * rate)
local allowed = 0
if tokens >= 1 then
  tokens = tokens - 1
  allowed = 1
end
redis.call('SET', tokens_key, tokens)
redis.call('SET', ts_key, now)
-- set TTLs to avoid unbounded growth
redis.call('PEXPIRE', tokens_key, 600000)
redis.call('PEXPIRE', ts_key, 600000)
return allowed
`)

func (l *RedisLimiter) Allow(key string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	now := time.Now().UnixMilli()
	k1 := l.keyNS + key + ":toks"
	k2 := l.keyNS + key + ":ts"
	res, err := luaTokenBucket.Run(ctx, l.rdb, []string{k1, k2}, l.rate, l.burst, now).Int()
	if err != nil {
		return false
	}
	return res == 1
}
