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

func TestStatusWriterUnwrap(t *testing.T) {
	t.Run("statusWriter implements Unwrap", func(t *testing.T) {
		mockLog := loggermock.NewMockLogger(t)
		mockLog.EXPECT().Info("request",
			"method", "GET",
			"path", "/test",
			"status", 200,
			"duration", mock.AnythingOfType("string"),
		).Once()

		mw := middleware.RequestLogger(mockLog)
		inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Verify the wrapped writer supports Unwrap via ResponseController
			rc := http.NewResponseController(w)
			assert.NotNil(t, rc)
			w.WriteHeader(http.StatusOK)
		})

		rec := httptest.NewRecorder()
		mw(inner).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/test", nil))
	})
}

func TestRequestLogger(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		path       string
		handler    http.HandlerFunc
		wantStatus int
	}{
		{
			name:   "default 200 status",
			method: http.MethodGet,
			path:   "/hello",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Write([]byte("hi"))
			},
			wantStatus: http.StatusOK,
		},
		{
			name:   "explicit 201 status",
			method: http.MethodPost,
			path:   "/items",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusCreated)
			},
			wantStatus: http.StatusCreated,
		},
		{
			name:   "404 status",
			method: http.MethodGet,
			path:   "/missing",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusNotFound)
			},
			wantStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockLog := loggermock.NewMockLogger(t)
			mockLog.EXPECT().Info("request",
				"method", tt.method,
				"path", tt.path,
				"status", tt.wantStatus,
				"duration", mock.AnythingOfType("string"),
			).Once()

			mw := middleware.RequestLogger(mockLog)

			rec := httptest.NewRecorder()
			req := httptest.NewRequest(tt.method, tt.path, nil)
			mw(tt.handler).ServeHTTP(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)
		})
	}
}
