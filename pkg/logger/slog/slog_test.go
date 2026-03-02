package slogimpl

import (
	"log/slog"
	"testing"

	"github.com/Abhishek2095/interview/pkg/logger"
	"github.com/stretchr/testify/assert"
)

func TestParseLevel(t *testing.T) {
	tests := []struct {
		input string
		want  slog.Level
	}{
		{"debug", slog.LevelDebug},
		{"DEBUG", slog.LevelDebug},
		{"warn", slog.LevelWarn},
		{"warning", slog.LevelWarn},
		{"error", slog.LevelError},
		{"ERROR", slog.LevelError},
		{"info", slog.LevelInfo},
		{"", slog.LevelInfo},
		{"unknown", slog.LevelInfo},
	}

	for _, tt := range tests {
		t.Run(tt.input+"→"+tt.want.String(), func(t *testing.T) {
			assert.Equal(t, tt.want, parseLevel(tt.input))
		})
	}
}

func TestNew(t *testing.T) {
	l := New("debug")
	assert.NotNil(t, l)

	// Verify it satisfies logger.Logger
	var _ logger.Logger = l
}

func TestWith(t *testing.T) {
	l := New("info")
	l2 := l.With("key", "value")
	assert.NotNil(t, l2)

	// With returns a new instance
	sl1 := l.(*slogLogger)
	sl2 := l2.(*slogLogger)
	assert.NotSame(t, sl1, sl2)
}
