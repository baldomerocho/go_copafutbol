// Package cache keeps the expensive read-side answers — standings above all —
// from being recomputed on every request.
//
// Redis is optional. Set REDIS_URL and the store is shared across processes, so
// several API instances behind the tunnel see the same cache and one instance
// invalidating a tournament clears it for all of them. Leave it unset and an
// in-process store takes over: same behaviour, same invalidation, just not shared.
// Nothing in the application code branches on which one is running.
package cache

import (
	"context"
	"encoding/json"
	"log"
	"sync"
	"time"
)

// Store is the contract both backends satisfy.
type Store interface {
	Get(ctx context.Context, key string) ([]byte, bool)
	Set(ctx context.Context, key string, value []byte, ttl time.Duration)
	// Delete removes every key under a prefix, which is how a tournament's
	// derived data is dropped when one of its matches changes.
	Delete(ctx context.Context, prefix string)
	Name() string
}

var (
	store Store = newMemoryStore()
	mu    sync.RWMutex
)

// Init selects the backend. Call it once at boot, after the config is loaded.
func Init(redisURL string) {
	mu.Lock()
	defer mu.Unlock()

	if redisURL == "" {
		store = newMemoryStore()
		log.Println("Cache: in-process (set REDIS_URL to share it across instances)")
		return
	}

	redis, err := newRedisStore(redisURL)
	if err != nil {
		log.Printf("Cache: Redis unreachable (%v); falling back to in-process", err)
		store = newMemoryStore()
		return
	}

	store = redis
	log.Println("Cache: Redis")
}

// Backend reports which store is active, for /health and the settings screen.
func Backend() string {
	mu.RLock()
	defer mu.RUnlock()
	return store.Name()
}

func active() Store {
	mu.RLock()
	defer mu.RUnlock()
	return store
}

// Remember returns the cached value for key, or computes it, stores it and
// returns it. A compute error is passed through and nothing is cached.
func Remember[T any](ctx context.Context, key string, ttl time.Duration, compute func() (T, error)) (T, error) {
	var zero T

	if raw, ok := active().Get(ctx, key); ok {
		var cached T
		if err := json.Unmarshal(raw, &cached); err == nil {
			return cached, nil
		}
		// A value that no longer parses belongs to an older shape; drop it.
		active().Delete(ctx, key)
	}

	value, err := compute()
	if err != nil {
		return zero, err
	}

	if encoded, err := json.Marshal(value); err == nil {
		active().Set(ctx, key, encoded, ttl)
	}
	return value, nil
}

// Forget drops every key under a prefix.
func Forget(ctx context.Context, prefix string) {
	active().Delete(ctx, prefix)
}

// --- In-process store ---

type memoryEntry struct {
	value     []byte
	expiresAt time.Time
}

type memoryStore struct {
	mu      sync.RWMutex
	entries map[string]memoryEntry
}

func newMemoryStore() *memoryStore {
	return &memoryStore{entries: map[string]memoryEntry{}}
}

func (s *memoryStore) Name() string { return "memory" }

func (s *memoryStore) Get(_ context.Context, key string) ([]byte, bool) {
	s.mu.RLock()
	entry, ok := s.entries[key]
	s.mu.RUnlock()

	if !ok {
		return nil, false
	}
	if time.Now().After(entry.expiresAt) {
		s.mu.Lock()
		delete(s.entries, key)
		s.mu.Unlock()
		return nil, false
	}
	return entry.value, true
}

func (s *memoryStore) Set(_ context.Context, key string, value []byte, ttl time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.entries[key] = memoryEntry{value: value, expiresAt: time.Now().Add(ttl)}
}

func (s *memoryStore) Delete(_ context.Context, prefix string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for key := range s.entries {
		if len(key) >= len(prefix) && key[:len(prefix)] == prefix {
			delete(s.entries, key)
		}
	}
}
