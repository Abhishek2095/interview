package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Abhishek2095/interview/internal/platform/middleware"
	"github.com/Abhishek2095/interview/pkg/logger/loggermock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestRecovery(t *testing.T) {
	t.Run("no panic passes through", func(t *testing.T) {
		mockLog := loggermock.NewMockLogger(t)
		// No EXPECT() for Error — auto-assertion will fail if Error is called

		mw := middleware.Recovery(mockLog)
		inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte("ok"))
		})

		rec := httptest.NewRecorder()
		mw(inner).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/test", nil))

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "ok", rec.Body.String())
	})

	t.Run("panic returns 500 and logs", func(t *testing.T) {
		mockLog := loggermock.NewMockLogger(t)
		mockLog.EXPECT().Error(
			"panic recovered",
			"error", "boom",
			"method", "GET",
			"path", "/test",
			"stack", mock.AnythingOfType("string"),
		).Once()

		mw := middleware.Recovery(mockLog)
		inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			panic("boom")
		})

		rec := httptest.NewRecorder()
		mw(inner).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/test", nil))

		assert.Equal(t, http.StatusInternalServerError, rec.Code)
		assert.Contains(t, rec.Body.String(), "Internal Server Error")
	})
}
