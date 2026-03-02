package memory_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Abhishek2095/interview/pkg/lock"
	lockmemory "github.com/Abhishek2095/interview/pkg/lock/memory"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var ctx = context.Background()

type lockHelper struct {
	t      *testing.T
	locker lock.Locker
}

func newLockHelper(t *testing.T) *lockHelper {
	t.Helper()
	return &lockHelper{t: t, locker: lockmemory.New()}
}

func TestMemoryLock_Acquire(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(h *lockHelper)
		key     string
		wantErr error
	}{
		{
			name: "success",
			key:  "key1",
		},
		{
			name: "already held returns ErrNotAcquired",
			setup: func(h *lockHelper) {
				_, err := h.locker.Acquire(ctx, "key1", time.Minute)
				require.NoError(h.t, err)
			},
			key:     "key1",
			wantErr: lock.ErrNotAcquired,
		},
		{
			name: "different keys are independent",
			setup: func(h *lockHelper) {
				_, err := h.locker.Acquire(ctx, "key1", time.Minute)
				require.NoError(h.t, err)
			},
			key: "key2",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newLockHelper(t)
			if tt.setup != nil {
				tt.setup(h)
			}

			lk, err := h.locker.Acquire(ctx, tt.key, time.Minute)
			if tt.wantErr != nil {
				assert.True(t, errors.Is(err, tt.wantErr))
				assert.Nil(t, lk)
			} else {
				require.NoError(t, err)
				assert.NotNil(t, lk)
			}
		})
	}
}

func TestMemoryLock_Release(t *testing.T) {
	t.Run("release allows re-acquire", func(t *testing.T) {
		locker := lockmemory.New()

		lk, err := locker.Acquire(ctx, "k", time.Minute)
		require.NoError(t, err)

		require.NoError(t, lk.Release(ctx))

		lk2, err := locker.Acquire(ctx, "k", time.Minute)
		require.NoError(t, err)
		assert.NotNil(t, lk2)
	})

	t.Run("double release returns ErrLockReleased", func(t *testing.T) {
		locker := lockmemory.New()
		lk, err := locker.Acquire(ctx, "k", time.Minute)
		require.NoError(t, err)
		require.NoError(t, lk.Release(ctx))
		err = lk.Release(ctx)
		assert.ErrorIs(t, err, lock.ErrLockReleased)
	})
}

func TestMemoryLock_TTL(t *testing.T) {
	t.Run("TTL expiry auto-releases", func(t *testing.T) {
		locker := lockmemory.New()

		_, err := locker.Acquire(ctx, "k", 10*time.Millisecond)
		require.NoError(t, err)

		time.Sleep(50 * time.Millisecond)

		lk, err := locker.Acquire(ctx, "k", time.Minute)
		require.NoError(t, err)
		assert.NotNil(t, lk)
	})

	t.Run("zero TTL holds indefinitely", func(t *testing.T) {
		locker := lockmemory.New()

		_, err := locker.Acquire(ctx, "k", 0)
		require.NoError(t, err)

		time.Sleep(10 * time.Millisecond)

		_, err = locker.Acquire(ctx, "k", 0)
		assert.True(t, errors.Is(err, lock.ErrNotAcquired))
	})
}
