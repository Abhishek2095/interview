package respond

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Abhishek2095/interview/internal/platform/apperr"
	"github.com/Abhishek2095/interview/pkg/logger/loggermock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestJSON(t *testing.T) {
	type payload struct {
		Name string `json:"name"`
		Age  int    `json:"age"`
	}

	tests := []struct {
		name       string
		status     int
		body       any
		wantStatus int
		wantBody   string
	}{
		{
			name:       "200 with struct body",
			status:     http.StatusOK,
			body:       payload{Name: "alice", Age: 30},
			wantStatus: http.StatusOK,
			wantBody:   `{"name":"alice","age":30}`,
		},
		{
			name:       "201 with map body",
			status:     http.StatusCreated,
			body:       map[string]string{"id": "abc-123"},
			wantStatus: http.StatusCreated,
			wantBody:   `{"id":"abc-123"}`,
		},
		{
			name:       "404 with slice body",
			status:     http.StatusNotFound,
			body:       []string{"a", "b"},
			wantStatus: http.StatusNotFound,
			wantBody:   `["a","b"]`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()

			JSON(w, tt.status, tt.body)

			assert.Equal(t, tt.wantStatus, w.Code)
			assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

			// Compare JSON semantically, not byte-for-byte (Encode adds trailing newline).
			var got, want any
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
			require.NoError(t, json.Unmarshal([]byte(tt.wantBody), &want))
			assert.Equal(t, want, got)
		})
	}
}

func TestError(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantError  string
		expectLog  bool
	}{
		{
			name:       "not found error returns 404",
			err:        apperr.NewNotFound("user"),
			wantStatus: http.StatusNotFound,
			wantError:  "user not found",
			expectLog:  false,
		},
		{
			name:       "validation error returns 422",
			err:        apperr.NewValidation("bad input"),
			wantStatus: http.StatusUnprocessableEntity,
			wantError:  "bad input",
			expectLog:  false,
		},
		{
			name:       "generic error returns 500 and logs",
			err:        errors.New("db timeout"),
			wantStatus: http.StatusInternalServerError,
			wantError:  "internal server error",
			expectLog:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			mockLog := loggermock.NewMockLogger(t)

			if tt.expectLog {
				mockLog.EXPECT().Error(mock.Anything, mock.Anything, mock.Anything).Return()
			}

			Error(w, tt.err, mockLog)

			assert.Equal(t, tt.wantStatus, w.Code)
			assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

			var result map[string]string
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &result))
			assert.Equal(t, tt.wantError, result["error"])
		})
	}
}
