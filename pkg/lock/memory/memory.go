package memory

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Abhishek2095/interview/pkg/lock"
)

type locker struct {
	mu    sync.Mutex
	locks map[string]*entry
}

type entry struct {
	mu       sync.Mutex
	released atomic.Bool
	cancel   func() // stops the TTL timer
}

// unlock marks the entry as released and unlocks the mutex.
// Returns true if this call performed the unlock, false if already released.
func (e *entry) unlock() bool {
	if e.released.CompareAndSwap(false, true) {
		e.mu.Unlock()
		return true
	}
	return false
}

// New creates an in-memory Locker backed by per-key mutexes.
func New() lock.Locker {
	return &locker{locks: make(map[string]*entry)}
}

// remove deletes the entry for key only if it is still the same pointer,
// preventing a TTL callback from removing a freshly-acquired entry.
func (l *locker) remove(key string, e *entry) {
	l.mu.Lock()
	if l.locks[key] == e {
		delete(l.locks, key)
	}
	l.mu.Unlock()
}

func (l *locker) Acquire(_ context.Context, key string, ttl time.Duration) (lock.Lock, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if existing, ok := l.locks[key]; ok && !existing.released.Load() {
		return nil, lock.ErrNotAcquired
	}

	// Always create a fresh entry to avoid reusing a spent atomic flag.
	e := &entry{}
	e.mu.Lock()
	l.locks[key] = e

	if ttl > 0 {
		timer := time.AfterFunc(ttl, func() {
			e.unlock()
			l.remove(key, e)
		})
		e.cancel = func() { timer.Stop() }
	}

	return &memLock{locker: l, key: key, entry: e}, nil
}

type memLock struct {
	locker *locker
	key    string
	entry  *entry
}

func (m *memLock) Release(_ context.Context) error {
	if m.entry.cancel != nil {
		m.entry.cancel()
	}
	if !m.entry.unlock() {
		return lock.ErrLockReleased
	}
	m.locker.remove(m.key, m.entry)
	return nil
}
