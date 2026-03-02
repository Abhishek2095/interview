package memory_test

import (
	"context"
	"testing"
	"time"

	"github.com/Abhishek2095/interview/pkg/cache"
	"github.com/Abhishek2095/interview/pkg/cache/memory"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var ctx = context.Background()

func TestMemoryCache_Get(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(c cache.Cache)
		key     string
		want    string
		wantErr error
	}{
		{
			name:  "key exists",
			setup: func(c cache.Cache) { c.Set(ctx, "k", "v", 0) },
			key:   "k",
			want:  "v",
		},
		{
			name:    "key not found",
			setup:   func(c cache.Cache) {},
			key:     "missing",
			wantErr: cache.ErrNotFound,
		},
		{
			name: "expired key returns ErrNotFound",
			setup: func(c cache.Cache) {
				c.Set(ctx, "k", "v", time.Millisecond)
				time.Sleep(5 * time.Millisecond)
			},
			key:     "k",
			wantErr: cache.ErrNotFound,
		},
		{
			name: "zero TTL never expires",
			setup: func(c cache.Cache) {
				c.Set(ctx, "k", "v", 0)
				time.Sleep(5 * time.Millisecond)
			},
			key:  "k",
			want: "v",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := memory.New()
			tt.setup(c)

			got, err := c.Get(ctx, tt.key)
			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				assert.Empty(t, got)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}

func TestMemoryCache_Set(t *testing.T) {
	tests := []struct {
		name  string
		setup func(c cache.Cache)
		key   string
		value string
		ttl   time.Duration
		want  string
	}{
		{
			name:  "with TTL",
			key:   "k",
			value: "v",
			ttl:   time.Minute,
			want:  "v",
		},
		{
			name:  "without TTL",
			key:   "k",
			value: "v",
			ttl:   0,
			want:  "v",
		},
		{
			name:  "overwrite existing",
			setup: func(c cache.Cache) { c.Set(ctx, "k", "v1", 0) },
			key:   "k",
			value: "v2",
			ttl:   0,
			want:  "v2",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := memory.New()
			if tt.setup != nil {
				tt.setup(c)
			}

			err := c.Set(ctx, tt.key, tt.value, tt.ttl)
			require.NoError(t, err)

			got, err := c.Get(ctx, tt.key)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestMemoryCache_Delete(t *testing.T) {
	tests := []struct {
		name  string
		setup func(c cache.Cache)
		key   string
	}{
		{
			name:  "existing key",
			setup: func(c cache.Cache) { c.Set(ctx, "k", "v", 0) },
			key:   "k",
		},
		{
			name:  "non-existent key",
			setup: func(c cache.Cache) {},
			key:   "nope",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := memory.New()
			tt.setup(c)

			err := c.Delete(ctx, tt.key)
			require.NoError(t, err)

			_, err = c.Get(ctx, tt.key)
			assert.ErrorIs(t, err, cache.ErrNotFound)
		})
	}
}

func TestMemoryCache_PingAndClose(t *testing.T) {
	t.Run("Ping returns nil", func(t *testing.T) {
		c := memory.New()
		assert.NoError(t, c.Ping(ctx))
	})

	t.Run("Close returns nil", func(t *testing.T) {
		c := memory.New()
		assert.NoError(t, c.Close())
	})

	t.Run("Set after Close returns ErrClosed", func(t *testing.T) {
		c := memory.New()
		c.Close()
		err := c.Set(ctx, "k", "v", 0)
		assert.ErrorIs(t, err, cache.ErrClosed)
	})
}
