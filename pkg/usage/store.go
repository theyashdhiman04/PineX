package usage

import (
	"context"
	"sync"

	"github.com/redis/go-redis/v9"
)

type Usage struct {
	Requests int64 `json:"requests"`
	Tokens   int64 `json:"tokens"`
}

type Store interface {
	IncrRequests(key string, n int64) error
	IncrTokens(key string, n int64) error
	Get(key string) (Usage, error)
}

type MemStore struct {
	mu sync.Mutex
	m  map[string]Usage
}

func NewMemStore() *MemStore { return &MemStore{m: make(map[string]Usage)} }

func (s *MemStore) IncrRequests(key string, n int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	u := s.m[key]
	u.Requests += n
	s.m[key] = u
	return nil
}
func (s *MemStore) IncrTokens(key string, n int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	u := s.m[key]
	u.Tokens += n
	s.m[key] = u
	return nil
}
func (s *MemStore) Get(key string) (Usage, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.m[key], nil
}

type RedisStore struct {
	rdb *redis.Client
	ns  string
}

func NewRedisStore(rdb *redis.Client, ns string) *RedisStore {
	if ns == "" {
		ns = "usage:"
	}
	return &RedisStore{rdb: rdb, ns: ns}
}

func (s *RedisStore) IncrRequests(key string, n int64) error {
	ctx := context.Background()
	return s.rdb.HIncrBy(ctx, s.ns+key, "requests", n).Err()
}
func (s *RedisStore) IncrTokens(key string, n int64) error {
	ctx := context.Background()
	return s.rdb.HIncrBy(ctx, s.ns+key, "tokens", n).Err()
}
func (s *RedisStore) Get(key string) (Usage, error) {
	ctx := context.Background()
	m, err := s.rdb.HGetAll(ctx, s.ns+key).Result()
	if err != nil {
		return Usage{}, err
	}
	var u Usage
	if v, ok := m["requests"]; ok {
		u.Requests = parseI64(v)
	}
	if v, ok := m["tokens"]; ok {
		u.Tokens = parseI64(v)
	}
	return u, nil
}

func parseI64(s string) int64 {
	var x int64
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < '0' || c > '9' {
			continue
		}
		x = x*10 + int64(c-'0')
	}
	return x
}
