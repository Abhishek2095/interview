package redis_test

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/Abhishek2095/interview/internal/platform/config"
	"github.com/Abhishek2095/interview/pkg/cache"
	cacheredis "github.com/Abhishek2095/interview/pkg/cache/redis"
	"github.com/Abhishek2095/interview/pkg/logger/loggermock"
	"github.com/alicebob/miniredis/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

var ctx = context.Background()

func setup(t *testing.T) (cache.Cache, *miniredis.Miniredis) {
	t.Helper()

	mr := miniredis.RunT(t)

	host, portStr, _ := splitAddr(mr.Addr())
	port, _ := strconv.Atoi(portStr)
	cfg := config.RedisConfig{
		Host: host,
		Port: port,
	}

	mockLog := loggermock.NewMockLogger(t)
	mockLog.EXPECT().Info("redis connected", "addr", mr.Addr(), "db", 0).Once()

	c, err := cacheredis.New(cfg, mockLog)
	require.NoError(t, err)

	return c, mr
}

func splitAddr(addr string) (string, string, error) {
	for i := len(addr) - 1; i >= 0; i-- {
		if addr[i] == ':' {
			return addr[:i], addr[i+1:], nil
		}
	}
	return addr, "", nil
}

func TestRedisCache_New(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		c, _ := setup(t)
		assert.NotNil(t, c)
	})

	t.Run("ping fails", func(t *testing.T) {
		mockLog := loggermock.NewMockLogger(t)

		cfg := config.RedisConfig{
			Host: "127.0.0.1",
			Port: 1, // nothing listening
		}

		c, err := cacheredis.New(cfg, mockLog)
		assert.Error(t, err)
		assert.Nil(t, c)
	})
}

func TestRedisCache_Get(t *testing.T) {
	tests := []struct {
		name    string
		seed    func(mr *miniredis.Miniredis)
		key     string
		want    string
		wantErr error
	}{
		{
			name: "key exists",
			seed: func(mr *miniredis.Miniredis) { mr.Set("k", "v") },
			key:  "k",
			want: "v",
		},
		{
			name:    "key not found returns ErrNotFound",
			seed:    func(mr *miniredis.Miniredis) {},
			key:     "missing",
			wantErr: cache.ErrNotFound,
		},
		{
			name: "expired key returns ErrNotFound",
			seed: func(mr *miniredis.Miniredis) {
				mr.Set("k", "v")
				mr.SetTTL("k", time.Millisecond)
				mr.FastForward(5 * time.Millisecond)
			},
			key:     "k",
			wantErr: cache.ErrNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, mr := setup(t)
			tt.seed(mr)

			got, err := c.Get(ctx, tt.key)
			if tt.wantErr != nil {
				assert.True(t, errors.Is(err, tt.wantErr), "expected %v, got %v", tt.wantErr, err)
				assert.Empty(t, got)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}

func TestRedisCache_Set(t *testing.T) {
	tests := []struct {
		name  string
		seed  func(mr *miniredis.Miniredis)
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
			seed:  func(mr *miniredis.Miniredis) { mr.Set("k", "v1") },
			key:   "k",
			value: "v2",
			ttl:   0,
			want:  "v2",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, mr := setup(t)
			if tt.seed != nil {
				tt.seed(mr)
			}

			err := c.Set(ctx, tt.key, tt.value, tt.ttl)
			require.NoError(t, err)

			got, err := mr.Get(tt.key)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)

			if tt.ttl > 0 {
				assert.True(t, mr.TTL(tt.key) > 0)
			}
		})
	}
}

func TestRedisCache_Delete(t *testing.T) {
	tests := []struct {
		name string
		seed func(mr *miniredis.Miniredis)
		key  string
	}{
		{
			name: "existing key",
			seed: func(mr *miniredis.Miniredis) { mr.Set("k", "v") },
			key:  "k",
		},
		{
			name: "non-existent key",
			seed: func(mr *miniredis.Miniredis) {},
			key:  "nope",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, mr := setup(t)
			tt.seed(mr)

			err := c.Delete(ctx, tt.key)
			require.NoError(t, err)

			assert.False(t, mr.Exists(tt.key))
		})
	}
}

func TestRedisCache_PingAndClose(t *testing.T) {
	t.Run("Ping ok", func(t *testing.T) {
		c, _ := setup(t)
		assert.NoError(t, c.Ping(ctx))
	})

	t.Run("Close then Ping errors", func(t *testing.T) {
		mr := miniredis.RunT(t)
		host, portStr, _ := splitAddr(mr.Addr())
		port, _ := strconv.Atoi(portStr)
		cfg := config.RedisConfig{Host: host, Port: port}

		mockLog := loggermock.NewMockLogger(t)
		mockLog.EXPECT().Info(mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Once()

		c, err := cacheredis.New(cfg, mockLog)
		require.NoError(t, err)

		require.NoError(t, c.Close())
		assert.Error(t, c.Ping(ctx))
	})
}
