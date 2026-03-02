package redis_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Abhishek2095/interview/pkg/lock"
	lockredis "github.com/Abhishek2095/interview/pkg/lock/redis"
	"github.com/alicebob/miniredis/v2"
	goredis "github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var ctx = context.Background()

func setup(t *testing.T) (lock.Locker, *miniredis.Miniredis, *goredis.Client) {
	t.Helper()

	mr := miniredis.RunT(t)
	client := goredis.NewClient(&goredis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { client.Close() })

	return lockredis.New(client), mr, client
}

func TestRedisLock_Acquire(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(locker lock.Locker, mr *miniredis.Miniredis)
		key     string
		wantErr error
	}{
		{
			name: "success",
			key:  "lock:key",
		},
		{
			name: "already held returns ErrNotAcquired",
			setup: func(locker lock.Locker, mr *miniredis.Miniredis) {
				_, err := locker.Acquire(ctx, "lock:key", time.Minute)
				if err != nil {
					panic(err)
				}
			},
			key:     "lock:key",
			wantErr: lock.ErrNotAcquired,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			locker, mr, _ := setup(t)
			if tt.setup != nil {
				tt.setup(locker, mr)
			}

			lk, err := locker.Acquire(ctx, tt.key, time.Minute)
			if tt.wantErr != nil {
				assert.True(t, errors.Is(err, tt.wantErr))
				assert.Nil(t, lk)
			} else {
				require.NoError(t, err)
				assert.NotNil(t, lk)
				assert.True(t, mr.Exists(tt.key))
			}
		})
	}

	t.Run("redis error propagated", func(t *testing.T) {
		mr := miniredis.RunT(t)
		client := goredis.NewClient(&goredis.Options{Addr: mr.Addr()})
		locker := lockredis.New(client)
		mr.Close()

		_, err := locker.Acquire(ctx, "k", time.Minute)
		assert.Error(t, err)
		assert.False(t, errors.Is(err, lock.ErrNotAcquired))
	})
}

func TestRedisLock_Release(t *testing.T) {
	t.Run("success releases key", func(t *testing.T) {
		locker, mr, _ := setup(t)

		lk, err := locker.Acquire(ctx, "lock:key", time.Minute)
		require.NoError(t, err)

		require.NoError(t, lk.Release(ctx))
		assert.False(t, mr.Exists("lock:key"))
	})

	t.Run("tampered value returns ErrLockReleased", func(t *testing.T) {
		locker, mr, _ := setup(t)

		lk, err := locker.Acquire(ctx, "lock:key", time.Minute)
		require.NoError(t, err)

		// Tamper: overwrite the lock value (simulates TTL expiry + re-acquire by another owner)
		mr.Set("lock:key", "different-uuid")

		err = lk.Release(ctx)
		assert.True(t, errors.Is(err, lock.ErrLockReleased))
		// Key should still exist (not deleted since owner didn't match)
		assert.True(t, mr.Exists("lock:key"))
	})

	t.Run("double release returns ErrLockReleased", func(t *testing.T) {
		locker, _, _ := setup(t)

		lk, err := locker.Acquire(ctx, "lock:key", time.Minute)
		require.NoError(t, err)

		require.NoError(t, lk.Release(ctx))

		err = lk.Release(ctx)
		assert.True(t, errors.Is(err, lock.ErrLockReleased))
	})
}

func TestRedisLock_TTL(t *testing.T) {
	t.Run("key expires and allows re-acquire", func(t *testing.T) {
		locker, mr, _ := setup(t)

		_, err := locker.Acquire(ctx, "k", 100*time.Millisecond)
		require.NoError(t, err)

		mr.FastForward(200 * time.Millisecond)
		assert.False(t, mr.Exists("k"))

		lk, err := locker.Acquire(ctx, "k", time.Minute)
		require.NoError(t, err)
		assert.NotNil(t, lk)
	})
}
