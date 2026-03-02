package memory

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Abhishek2095/interview/pkg/cache"
)

type entry struct {
	value  string
	expiry time.Time // zero means no expiry
}

func (e *entry) expired() bool {
	return !e.expiry.IsZero() && time.Now().After(e.expiry)
}

type memoryCache struct {
	data      sync.Map
	closed    atomic.Bool
	closeOnce sync.Once
}

// New creates an in-memory Cache backed by a sync.Map.
func New() cache.Cache {
	return &memoryCache{}
}

func (c *memoryCache) Get(_ context.Context, key string) (string, error) {
	if c.closed.Load() {
		return "", cache.ErrClosed
	}

	val, ok := c.data.Load(key)
	if !ok {
		return "", cache.ErrNotFound
	}

	e, ok2 := val.(*entry)
	if !ok2 {
		c.data.Delete(key)
		return "", cache.ErrNotFound
	}
	if e.expired() {
		// CompareAndDelete only removes the entry if the pointer hasn't
		// changed since we loaded it, avoiding the TOCTOU race where a
		// concurrent Set stores a fresh entry on the same key.
		c.data.CompareAndDelete(key, val)
		return "", cache.ErrNotFound
	}

	return e.value, nil
}

func (c *memoryCache) Set(_ context.Context, key, value string, ttl time.Duration) error {
	if c.closed.Load() {
		return cache.ErrClosed
	}

	e := &entry{value: value}
	if ttl > 0 {
		e.expiry = time.Now().Add(ttl)
	}
	c.data.Store(key, e)
	return nil
}

func (c *memoryCache) Delete(_ context.Context, key string) error {
	if c.closed.Load() {
		return cache.ErrClosed
	}
	c.data.Delete(key)
	return nil
}

func (c *memoryCache) Ping(_ context.Context) error {
	if c.closed.Load() {
		return cache.ErrClosed
	}
	return nil
}

func (c *memoryCache) Close() error {
	c.closeOnce.Do(func() {
		c.closed.Store(true)
		c.data.Range(func(key, _ any) bool {
			c.data.Delete(key)
			return true
		})
	})
	return nil
}
