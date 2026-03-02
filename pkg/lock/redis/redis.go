package redis

import (
	"context"
	"errors"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"github.com/Abhishek2095/interview/pkg/lock"
)

// releaseScript deletes the key only if the stored value matches (owner check).
var releaseScript = redis.NewScript(`
if redis.call("get", KEYS[1]) == ARGV[1] then
	return redis.call("del", KEYS[1])
end
return 0
`)

type locker struct {
	client *redis.Client
}

// New creates a Redis-backed distributed Locker.
func New(client *redis.Client) lock.Locker {
	return &locker{client: client}
}

func (l *locker) Acquire(ctx context.Context, key string, ttl time.Duration) (lock.Lock, error) {
	value := uuid.NewString()

	err := l.client.SetArgs(ctx, key, value, redis.SetArgs{
		Mode: "NX",
		TTL:  ttl,
	}).Err()
	if errors.Is(err, redis.Nil) {
		return nil, lock.ErrNotAcquired
	}
	if err != nil {
		return nil, err
	}

	return &redisLock{client: l.client, key: key, value: value}, nil
}

type redisLock struct {
	client   *redis.Client
	key      string
	value    string
	released atomic.Bool
}

func (rl *redisLock) Release(ctx context.Context) error {
	if !rl.released.CompareAndSwap(false, true) {
		return lock.ErrLockReleased
	}
	result, err := releaseScript.Run(ctx, rl.client, []string{rl.key}, rl.value).Int64()
	if err != nil {
		return err
	}
	if result == 0 {
		return lock.ErrLockReleased // TTL expired before manual release
	}
	return nil
}
