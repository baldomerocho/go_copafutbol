package cache

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

// redisStore is the shared backend. Every key is namespaced so the database can
// host other things without a prefix scan touching them.
type redisStore struct {
	client *redis.Client
}

const keyspace = "copafutbol:"

func newRedisStore(url string) (*redisStore, error) {
	options, err := redis.ParseURL(url)
	if err != nil {
		return nil, err
	}

	client := redis.NewClient(options)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		client.Close()
		return nil, err
	}

	return &redisStore{client: client}, nil
}

func (s *redisStore) Name() string { return "redis" }

func (s *redisStore) Get(ctx context.Context, key string) ([]byte, bool) {
	value, err := s.client.Get(ctx, keyspace+key).Bytes()
	if err != nil {
		return nil, false
	}
	return value, true
}

func (s *redisStore) Set(ctx context.Context, key string, value []byte, ttl time.Duration) {
	s.client.Set(ctx, keyspace+key, value, ttl)
}

// Delete removes every key under a prefix. SCAN is used rather than KEYS so a
// large keyspace is walked in bounded chunks instead of blocking the server.
func (s *redisStore) Delete(ctx context.Context, prefix string) {
	pattern := keyspace + prefix + "*"

	var cursor uint64
	for {
		keys, next, err := s.client.Scan(ctx, cursor, pattern, 256).Result()
		if err != nil {
			return
		}
		if len(keys) > 0 {
			s.client.Del(ctx, keys...)
		}
		if next == 0 {
			return
		}
		cursor = next
	}
}
