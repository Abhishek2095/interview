package resource_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/Abhishek2095/interview/internal/resource"
	"github.com/Abhishek2095/interview/pkg/logger/loggermock"
)

// ---------------------------------------------------------------------------
// mockResourceSvc – inline mock implementing resource.ResourceService
// ---------------------------------------------------------------------------

type mockResourceSvc struct {
	mock.Mock
}

func (m *mockResourceSvc) Create(ctx context.Context, r *resource.Resource) error {
	args := m.Called(ctx, r)
	return args.Error(0)
}

func (m *mockResourceSvc) GetByID(ctx context.Context, id uint) (*resource.Resource, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*resource.Resource), args.Error(1)
}

func (m *mockResourceSvc) Update(ctx context.Context, r *resource.Resource) error {
	args := m.Called(ctx, r)
	return args.Error(0)
}

func (m *mockResourceSvc) Delete(ctx context.Context, id uint) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *mockResourceSvc) List(ctx context.Context) ([]resource.Resource, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]resource.Resource), args.Error(1)
}

// ---------------------------------------------------------------------------
// helpers
// ---------------------------------------------------------------------------

// newHandlerWithMux creates a *resource.Handler backed by the provided service
// mock and registers its routes on a fresh *http.ServeMux, which is returned
// so callers can use PathValue-aware routing.
func newHandlerWithMux(svc resource.ResourceService, log *loggermock.MockLogger) (*resource.Handler, *http.ServeMux) {
	h := resource.NewHandler(svc, log)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /resources", h.Create)
	mux.HandleFunc("GET /resources", h.List)
	mux.HandleFunc("GET /resources/{id}", h.Get)
	mux.HandleFunc("PUT /resources/{id}", h.Update)
	mux.HandleFunc("DELETE /resources/{id}", h.Delete)
	return h, mux
}

func mustMarshal(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	require.NoError(t, err)
	return b
}

// ---------------------------------------------------------------------------
// TestResourceHandler_Create
// ---------------------------------------------------------------------------

func TestResourceHandler_Create(t *testing.T) {
	tests := []struct {
		name       string
		body       []byte
		setupMock  func(svc *mockResourceSvc)
		wantStatus int
	}{
		{
			name: "201 created",
			body: mustMarshal(t, map[string]any{"tenant_id": 1, "resource_type": "document"}),
			setupMock: func(svc *mockResourceSvc) {
				svc.On("Create", mock.Anything, mock.AnythingOfType("*resource.Resource")).
					Return(nil)
			},
			wantStatus: http.StatusCreated,
		},
		{
			name:       "400 bad JSON",
			body:       []byte(`{invalid json`),
			setupMock:  func(svc *mockResourceSvc) {},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "400 service error",
			body: mustMarshal(t, map[string]any{"tenant_id": 2, "resource_type": "image"}),
			setupMock: func(svc *mockResourceSvc) {
				svc.On("Create", mock.Anything, mock.AnythingOfType("*resource.Resource")).
					Return(errors.New("validation failed"))
			},
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &mockResourceSvc{}
			log := loggermock.NewMockLogger(t)
			tt.setupMock(svc)
			_, mux := newHandlerWithMux(svc, log)

			req := httptest.NewRequest(http.MethodPost, "/resources", bytes.NewReader(tt.body))
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)
			svc.AssertExpectations(t)
		})
	}
}

// ---------------------------------------------------------------------------
// TestResourceHandler_Get
// ---------------------------------------------------------------------------

func TestResourceHandler_Get(t *testing.T) {
	validResource := &resource.Resource{TenantID: 1, ResourceType: "document"}
	validResource.ID = 1

	tests := []struct {
		name       string
		path       string
		setupMock  func(svc *mockResourceSvc)
		wantStatus int
	}{
		{
			name: "200 ok",
			path: "/resources/1",
			setupMock: func(svc *mockResourceSvc) {
				svc.On("GetByID", mock.Anything, uint(1)).Return(validResource, nil)
			},
			wantStatus: http.StatusOK,
		},
		{
			name:       "400 bad id",
			path:       "/resources/abc",
			setupMock:  func(svc *mockResourceSvc) {},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "404 not found",
			path: "/resources/99",
			setupMock: func(svc *mockResourceSvc) {
				svc.On("GetByID", mock.Anything, uint(99)).Return(nil, gorm.ErrRecordNotFound)
			},
			wantStatus: http.StatusNotFound,
		},
		{
			name: "500 internal error",
			path: "/resources/50",
			setupMock: func(svc *mockResourceSvc) {
				svc.On("GetByID", mock.Anything, uint(50)).Return(nil, errors.New("connection lost"))
			},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &mockResourceSvc{}
			log := loggermock.NewMockLogger(t)
			tt.setupMock(svc)
			_, mux := newHandlerWithMux(svc, log)

			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)
			svc.AssertExpectations(t)
		})
	}
}

// ---------------------------------------------------------------------------
// TestResourceHandler_Update
// ---------------------------------------------------------------------------

func TestResourceHandler_Update(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		body       []byte
		setupMock  func(svc *mockResourceSvc)
		wantStatus int
	}{
		{
			name: "200 ok",
			path: "/resources/3",
			body: mustMarshal(t, map[string]any{"tenant_id": 1, "resource_type": "video"}),
			setupMock: func(svc *mockResourceSvc) {
				svc.On("Update", mock.Anything, mock.AnythingOfType("*resource.Resource")).
					Return(nil)
			},
			wantStatus: http.StatusOK,
		},
		{
			name:       "400 bad id",
			path:       "/resources/xyz",
			body:       mustMarshal(t, map[string]any{"tenant_id": 1, "resource_type": "video"}),
			setupMock:  func(svc *mockResourceSvc) {},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "400 bad JSON",
			path:       "/resources/3",
			body:       []byte(`not json`),
			setupMock:  func(svc *mockResourceSvc) {},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "404 record not found",
			path: "/resources/7",
			body: mustMarshal(t, map[string]any{"tenant_id": 1, "resource_type": "audio"}),
			setupMock: func(svc *mockResourceSvc) {
				svc.On("Update", mock.Anything, mock.AnythingOfType("*resource.Resource")).
					Return(gorm.ErrRecordNotFound)
			},
			wantStatus: http.StatusNotFound,
		},
		{
			name: "400 validation / other service error",
			path: "/resources/8",
			body: mustMarshal(t, map[string]any{"tenant_id": 1, "resource_type": "image"}),
			setupMock: func(svc *mockResourceSvc) {
				svc.On("Update", mock.Anything, mock.AnythingOfType("*resource.Resource")).
					Return(errors.New("Key: 'Resource.ResourceType' Error:Field validation"))
			},
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &mockResourceSvc{}
			log := loggermock.NewMockLogger(t)
			tt.setupMock(svc)
			_, mux := newHandlerWithMux(svc, log)

			req := httptest.NewRequest(http.MethodPut, tt.path, bytes.NewReader(tt.body))
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)
			svc.AssertExpectations(t)
		})
	}
}

// ---------------------------------------------------------------------------
// TestResourceHandler_Delete
// ---------------------------------------------------------------------------

func TestResourceHandler_Delete(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		setupMock  func(svc *mockResourceSvc)
		wantStatus int
	}{
		{
			name: "204 no content",
			path: "/resources/5",
			setupMock: func(svc *mockResourceSvc) {
				svc.On("Delete", mock.Anything, uint(5)).Return(nil)
			},
			wantStatus: http.StatusNoContent,
		},
		{
			name:       "400 bad id",
			path:       "/resources/notanid",
			setupMock:  func(svc *mockResourceSvc) {},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "500 internal error",
			path: "/resources/6",
			setupMock: func(svc *mockResourceSvc) {
				svc.On("Delete", mock.Anything, uint(6)).Return(errors.New("disk failure"))
			},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &mockResourceSvc{}
			log := loggermock.NewMockLogger(t)
			tt.setupMock(svc)
			_, mux := newHandlerWithMux(svc, log)

			req := httptest.NewRequest(http.MethodDelete, tt.path, nil)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)
			svc.AssertExpectations(t)
		})
	}
}

// ---------------------------------------------------------------------------
// TestResourceHandler_List
// ---------------------------------------------------------------------------

func TestResourceHandler_List(t *testing.T) {
	tests := []struct {
		name       string
		setupMock  func(svc *mockResourceSvc)
		wantStatus int
		wantLen    int
	}{
		{
			name: "200 ok with resources",
			setupMock: func(svc *mockResourceSvc) {
				resources := []resource.Resource{
					{TenantID: 1, ResourceType: "document"},
					{TenantID: 2, ResourceType: "image"},
				}
				svc.On("List", mock.Anything).Return(resources, nil)
			},
			wantStatus: http.StatusOK,
			wantLen:    2,
		},
		{
			name: "500 internal error",
			setupMock: func(svc *mockResourceSvc) {
				svc.On("List", mock.Anything).Return(nil, errors.New("db gone away"))
			},
			wantStatus: http.StatusInternalServerError,
			wantLen:    0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &mockResourceSvc{}
			log := loggermock.NewMockLogger(t)
			tt.setupMock(svc)
			_, mux := newHandlerWithMux(svc, log)

			req := httptest.NewRequest(http.MethodGet, "/resources", nil)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)

			if tt.wantStatus == http.StatusOK {
				var body []resource.Resource
				require.NoError(t, json.NewDecoder(rec.Body).Decode(&body))
				assert.Len(t, body, tt.wantLen)
			}
			svc.AssertExpectations(t)
		})
	}
}
