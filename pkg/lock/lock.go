package lock

import (
	"context"
	"errors"
	"time"
)

var (
	// ErrNotAcquired is returned when a lock cannot be obtained (already held).
	ErrNotAcquired = errors.New("lock: not acquired")

	// ErrLockReleased is returned when Release is called on a lock that was
	// already released (either explicitly or by TTL expiry).
	ErrLockReleased = errors.New("lock: already released")
)

// Locker acquires distributed or local locks by key.
type Locker interface {
	// Acquire obtains a lock for the given key with the specified TTL.
	//
	// A ttl of 0 means no automatic expiry — the lock is held until Release
	// is called or the process dies. For the Redis implementation a ttl=0
	// lock survives process restarts and must be released manually.
	//
	// The in-memory implementation is non-blocking and does not respect
	// context deadlines; it returns ErrNotAcquired immediately if the lock
	// is already held.
	Acquire(ctx context.Context, key string, ttl time.Duration) (Lock, error)
}

// Lock represents a held lock that can be released.
type Lock interface {
	// Release releases the lock. Calling Release on an already-released
	// lock returns ErrLockReleased.
	Release(ctx context.Context) error
}
