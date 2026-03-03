package server_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Abhishek2095/interview/internal/platform/server"
	"github.com/Abhishek2095/interview/pkg/cache/cachemock"
	"github.com/Abhishek2095/interview/pkg/logger/loggermock"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func newGormDB(t *testing.T, pingErr error) *gorm.DB {
	t.Helper()
	db, sqlMock, err := sqlmock.New(sqlmock.MonitorPingsOption(true))
	require.NoError(t, err)
	t.Cleanup(func() { db.Close() })

	if pingErr != nil {
		sqlMock.ExpectPing().WillReturnError(pingErr)
	} else {
		sqlMock.ExpectPing()
	}

	gormDB, err := gorm.Open(mysql.New(mysql.Config{
		Conn:                      db,
		SkipInitializeWithVersion: true,
	}), &gorm.Config{
		DisableAutomaticPing: true,
	})
	require.NoError(t, err)
	return gormDB
}

type readyResponse struct {
	Status string            `json:"status"`
	Checks map[string]string `json:"checks"`
}

func TestHealthHandler_Live(t *testing.T) {
	mockLog := loggermock.NewMockLogger(t)
	h := &server.HealthHandler{
		DB:    newGormDB(t, nil),
		Cache: cachemock.NewMockCache(t),
		Log:   mockLog,
	}

	req := httptest.NewRequest(http.MethodGet, "/live", nil)
	rec := httptest.NewRecorder()
	h.Live(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var body map[string]string
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&body))
	assert.Equal(t, "ok", body["status"])
}

func TestHealthHandler_Ready(t *testing.T) {
	tests := []struct {
		name       string
		dbErr      error
		cacheErr   error
		wantStatus int
		wantDB     string
		wantRedis  string
	}{
		{
			name:       "all healthy",
			wantStatus: http.StatusOK,
			wantDB:     "ok",
			wantRedis:  "ok",
		},
		{
			name:       "database down",
			dbErr:      fmt.Errorf("db down"),
			wantStatus: http.StatusServiceUnavailable,
			wantDB:     "db down",
			wantRedis:  "ok",
		},
		{
			name:       "cache down",
			cacheErr:   fmt.Errorf("cache down"),
			wantStatus: http.StatusServiceUnavailable,
			wantDB:     "ok",
			wantRedis:  "cache down",
		},
		{
			name:       "both down",
			dbErr:      fmt.Errorf("db down"),
			cacheErr:   fmt.Errorf("cache down"),
			wantStatus: http.StatusServiceUnavailable,
			wantDB:     "db down",
			wantRedis:  "cache down",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gormDB := newGormDB(t, tt.dbErr)
			mockCache := cachemock.NewMockCache(t)

			if tt.cacheErr != nil {
				mockCache.EXPECT().Ping(mock.Anything).Return(tt.cacheErr).Once()
			} else {
				mockCache.EXPECT().Ping(mock.Anything).Return(nil).Once()
			}

			mockLog := loggermock.NewMockLogger(t)
			h := &server.HealthHandler{DB: gormDB, Cache: mockCache, Log: mockLog}

			req := httptest.NewRequest(http.MethodGet, "/ready", nil)
			rec := httptest.NewRecorder()
			h.Ready(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)

			var resp readyResponse
			require.NoError(t, json.NewDecoder(rec.Body).Decode(&resp))

			assert.Equal(t, tt.wantDB, resp.Checks["database"])
			assert.Equal(t, tt.wantRedis, resp.Checks["redis"])

			if tt.wantStatus == http.StatusOK {
				assert.Equal(t, "ok", resp.Status)
			} else {
				assert.Equal(t, "unavailable", resp.Status)
			}
		})
	}
}
