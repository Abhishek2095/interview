package apperr

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewNotFound(t *testing.T) {
	tests := []struct {
		name         string
		resource     string
		wantMsg      string
		wantSentinel error
	}{
		{
			name:         "user not found",
			resource:     "user",
			wantMsg:      "user not found",
			wantSentinel: ErrNotFound,
		},
		{
			name:         "group not found",
			resource:     "group",
			wantMsg:      "group not found",
			wantSentinel: ErrNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := NewNotFound(tt.resource)

			require.Error(t, err)
			assert.Equal(t, tt.wantMsg, err.Error())
			assert.True(t, errors.Is(err, tt.wantSentinel), "expected errors.Is to match ErrNotFound")
			assert.False(t, errors.Is(err, ErrValidation), "NotFoundError must not match ErrValidation")

			// Type assertion: NotFoundError has Resource field.
			var nfErr *NotFoundError
			require.True(t, errors.As(err, &nfErr))
			assert.Equal(t, tt.resource, nfErr.Resource)
		})
	}
}

func TestNewValidation(t *testing.T) {
	tests := []struct {
		name    string
		msg     string
		wantMsg string
	}{
		{
			name:    "bad input validation error",
			msg:     "bad input",
			wantMsg: "bad input",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := NewValidation(tt.msg)

			require.Error(t, err)
			assert.Equal(t, tt.wantMsg, err.Error())
			assert.True(t, errors.Is(err, ErrValidation), "expected errors.Is to match ErrValidation")
			assert.False(t, errors.Is(err, ErrNotFound), "ValidationError must not match ErrNotFound")

			// Type assertion: ValidationError has Message field.
			var vErr *ValidationError
			require.True(t, errors.As(err, &vErr))
			assert.Equal(t, tt.msg, vErr.Message)
		})
	}
}

func TestSentinelErrorsAreDistinct(t *testing.T) {
	tests := []struct {
		name      string
		err       error
		matchIs   error
		noMatchIs error
	}{
		{
			name:      "NotFoundError does not match ErrValidation",
			err:       NewNotFound("x"),
			matchIs:   ErrNotFound,
			noMatchIs: ErrValidation,
		},
		{
			name:      "ValidationError does not match ErrNotFound",
			err:       NewValidation("x"),
			matchIs:   ErrValidation,
			noMatchIs: ErrNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.True(t, errors.Is(tt.err, tt.matchIs))
			assert.False(t, errors.Is(tt.err, tt.noMatchIs))
		})
	}
}
