package cache

import (
	"context"
	"errors"
	"time"
)

// ErrNotFound is returned by Get when the key does not exist.
var ErrNotFound = errors.New("cache: key not found")

// ErrClosed is returned when an operation is attempted on a closed cache.
var ErrClosed = errors.New("cache: closed")

// Cache is an abstraction over key-value stores such as Redis or an in-memory map.
type Cache interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key, value string, ttl time.Duration) error // 0 = no expiry
	Delete(ctx context.Context, key string) error
	Ping(ctx context.Context) error
	Close() error
}
