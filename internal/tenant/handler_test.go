package tenant_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Abhishek2095/interview/internal/tenant"
	"github.com/Abhishek2095/interview/pkg/logger/loggermock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// mockTenantSvc is an inline testify/mock implementation of tenant.TenantService.
type mockTenantSvc struct {
	mock.Mock
}

func (m *mockTenantSvc) Create(ctx context.Context, t *tenant.Tenant) error {
	return m.Called(ctx, t).Error(0)
}

func (m *mockTenantSvc) GetByID(ctx context.Context, id uint) (*tenant.Tenant, error) {
	args := m.Called(ctx, id)
	v := args.Get(0)
	if v == nil {
		return nil, args.Error(1)
	}
	return v.(*tenant.Tenant), args.Error(1)
}

func (m *mockTenantSvc) Update(ctx context.Context, t *tenant.Tenant) error {
	return m.Called(ctx, t).Error(0)
}

func (m *mockTenantSvc) Delete(ctx context.Context, id uint) error {
	return m.Called(ctx, id).Error(0)
}

func (m *mockTenantSvc) List(ctx context.Context) ([]tenant.Tenant, error) {
	args := m.Called(ctx)
	v := args.Get(0)
	if v == nil {
		return nil, args.Error(1)
	}
	return v.([]tenant.Tenant), args.Error(1)
}

// newHandlerRequest creates an httptest.Request with an optional JSON body and,
// when id is non-empty, sets the "id" path value so that r.PathValue("id") works.
func newHandlerRequest(method, target, body, pathID string) *http.Request {
	var req *http.Request
	if body != "" {
		req = httptest.NewRequest(method, target, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
	} else {
		req = httptest.NewRequest(method, target, nil)
	}
	if pathID != "" {
		req.SetPathValue("id", pathID)
	}
	return req
}

// decodeErrResp is a helper that decodes a JSON error response body.
func decodeErrResp(t *testing.T, rec *httptest.ResponseRecorder) map[string]string {
	t.Helper()
	var body map[string]string
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&body))
	return body
}

func TestTenantHandler_Create(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		setupSvc   func(s *mockTenantSvc)
		wantStatus int
		wantName   string // non-empty means we check the response tenant name
		wantErrKey bool   // true means we check for "error" key in body
	}{
		{
			name: "valid JSON body - 201 created",
			body: `{"name":"Acme Corp"}`,
			setupSvc: func(s *mockTenantSvc) {
				s.On("Create", mock.Anything, mock.AnythingOfType("*tenant.Tenant")).
					Return(nil).Once()
			},
			wantStatus: http.StatusCreated,
			wantName:   "Acme Corp",
		},
		{
			name:       "invalid JSON body - 400",
			body:       `{not valid json`,
			setupSvc:   func(s *mockTenantSvc) {},
			wantStatus: http.StatusBadRequest,
			wantErrKey: true,
		},
		{
			name: "service validation error - 400",
			body: `{"name":""}`,
			setupSvc: func(s *mockTenantSvc) {
				s.On("Create", mock.Anything, mock.AnythingOfType("*tenant.Tenant")).
					Return(errors.New("Key: 'Tenant.Name' Error:Field validation for 'Name' failed on the 'required' tag")).Once()
			},
			wantStatus: http.StatusBadRequest,
			wantErrKey: true,
		},
		{
			name: "service error - 400",
			body: `{"name":"Acme Corp"}`,
			setupSvc: func(s *mockTenantSvc) {
				s.On("Create", mock.Anything, mock.AnythingOfType("*tenant.Tenant")).
					Return(errors.New("db error")).Once()
			},
			wantStatus: http.StatusBadRequest,
			wantErrKey: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &mockTenantSvc{}
			tt.setupSvc(svc)
			log := loggermock.NewMockLogger(t)

			h := tenant.NewHandler(svc, log)
			req := newHandlerRequest(http.MethodPost, "/tenants", tt.body, "")
			rec := httptest.NewRecorder()
			h.Create(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)

			if tt.wantName != "" {
				var resp tenant.Tenant
				require.NoError(t, json.NewDecoder(rec.Body).Decode(&resp))
				assert.Equal(t, tt.wantName, resp.Name)
			}
			if tt.wantErrKey {
				body := decodeErrResp(t, rec)
				assert.NotEmpty(t, body["error"])
			}
			svc.AssertExpectations(t)
		})
	}
}

func TestTenantHandler_Get(t *testing.T) {
	tests := []struct {
		name       string
		pathID     string
		setupSvc   func(s *mockTenantSvc)
		wantStatus int
		wantName   string
		wantErrKey bool
	}{
		{
			name:   "valid id - 200",
			pathID: "1",
			setupSvc: func(s *mockTenantSvc) {
				s.On("GetByID", mock.Anything, uint(1)).
					Return(&tenant.Tenant{Name: "Acme Corp"}, nil).Once()
			},
			wantStatus: http.StatusOK,
			wantName:   "Acme Corp",
		},
		{
			name:       "invalid id string - 400",
			pathID:     "abc",
			setupSvc:   func(s *mockTenantSvc) {},
			wantStatus: http.StatusBadRequest,
			wantErrKey: true,
		},
		{
			name:   "not found - gorm.ErrRecordNotFound - 404",
			pathID: "99",
			setupSvc: func(s *mockTenantSvc) {
				s.On("GetByID", mock.Anything, uint(99)).
					Return(nil, gorm.ErrRecordNotFound).Once()
			},
			wantStatus: http.StatusNotFound,
			wantErrKey: true,
		},
		{
			name:   "service error - 500",
			pathID: "1",
			setupSvc: func(s *mockTenantSvc) {
				s.On("GetByID", mock.Anything, uint(1)).
					Return(nil, errors.New("internal error")).Once()
			},
			wantStatus: http.StatusInternalServerError,
			wantErrKey: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &mockTenantSvc{}
			tt.setupSvc(svc)
			log := loggermock.NewMockLogger(t)

			h := tenant.NewHandler(svc, log)
			req := newHandlerRequest(http.MethodGet, "/tenants/"+tt.pathID, "", tt.pathID)
			rec := httptest.NewRecorder()
			h.Get(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)

			if tt.wantName != "" {
				var resp tenant.Tenant
				require.NoError(t, json.NewDecoder(rec.Body).Decode(&resp))
				assert.Equal(t, tt.wantName, resp.Name)
			}
			if tt.wantErrKey {
				body := decodeErrResp(t, rec)
				assert.NotEmpty(t, body["error"])
			}
			svc.AssertExpectations(t)
		})
	}
}

func TestTenantHandler_Update(t *testing.T) {
	tests := []struct {
		name       string
		pathID     string
		body       string
		setupSvc   func(s *mockTenantSvc)
		wantStatus int
		wantName   string
		wantErrKey bool
	}{
		{
			name:   "valid id and body - 200",
			pathID: "1",
			body:   `{"name":"Updated Corp"}`,
			setupSvc: func(s *mockTenantSvc) {
				s.On("Update", mock.Anything, mock.AnythingOfType("*tenant.Tenant")).
					Return(nil).Once()
			},
			wantStatus: http.StatusOK,
			wantName:   "Updated Corp",
		},
		{
			name:       "invalid id - 400",
			pathID:     "xyz",
			body:       `{"name":"Updated Corp"}`,
			setupSvc:   func(s *mockTenantSvc) {},
			wantStatus: http.StatusBadRequest,
			wantErrKey: true,
		},
		{
			name:       "invalid JSON body - 400",
			pathID:     "1",
			body:       `{bad json`,
			setupSvc:   func(s *mockTenantSvc) {},
			wantStatus: http.StatusBadRequest,
			wantErrKey: true,
		},
		{
			name:   "not found - gorm.ErrRecordNotFound - 404",
			pathID: "99",
			body:   `{"name":"Updated Corp"}`,
			setupSvc: func(s *mockTenantSvc) {
				s.On("Update", mock.Anything, mock.AnythingOfType("*tenant.Tenant")).
					Return(gorm.ErrRecordNotFound).Once()
			},
			wantStatus: http.StatusNotFound,
			wantErrKey: true,
		},
		{
			name:   "validation error - 400",
			pathID: "1",
			body:   `{"name":"Updated Corp"}`,
			setupSvc: func(s *mockTenantSvc) {
				s.On("Update", mock.Anything, mock.AnythingOfType("*tenant.Tenant")).
					Return(errors.New("validation failed")).Once()
			},
			wantStatus: http.StatusBadRequest,
			wantErrKey: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &mockTenantSvc{}
			tt.setupSvc(svc)
			log := loggermock.NewMockLogger(t)

			h := tenant.NewHandler(svc, log)
			req := newHandlerRequest(http.MethodPut, "/tenants/"+tt.pathID, tt.body, tt.pathID)
			rec := httptest.NewRecorder()
			h.Update(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)

			if tt.wantName != "" {
				var resp tenant.Tenant
				require.NoError(t, json.NewDecoder(rec.Body).Decode(&resp))
				assert.Equal(t, tt.wantName, resp.Name)
			}
			if tt.wantErrKey {
				body := decodeErrResp(t, rec)
				assert.NotEmpty(t, body["error"])
			}
			svc.AssertExpectations(t)
		})
	}
}

func TestTenantHandler_Delete(t *testing.T) {
	tests := []struct {
		name       string
		pathID     string
		setupSvc   func(s *mockTenantSvc)
		wantStatus int
		wantErrKey bool
	}{
		{
			name:   "valid id - 204",
			pathID: "1",
			setupSvc: func(s *mockTenantSvc) {
				s.On("Delete", mock.Anything, uint(1)).
					Return(nil).Once()
			},
			wantStatus: http.StatusNoContent,
		},
		{
			name:       "invalid id - 400",
			pathID:     "abc",
			setupSvc:   func(s *mockTenantSvc) {},
			wantStatus: http.StatusBadRequest,
			wantErrKey: true,
		},
		{
			name:   "service error - 500",
			pathID: "1",
			setupSvc: func(s *mockTenantSvc) {
				s.On("Delete", mock.Anything, uint(1)).
					Return(errors.New("delete failed")).Once()
			},
			wantStatus: http.StatusInternalServerError,
			wantErrKey: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &mockTenantSvc{}
			tt.setupSvc(svc)
			log := loggermock.NewMockLogger(t)

			h := tenant.NewHandler(svc, log)
			req := newHandlerRequest(http.MethodDelete, "/tenants/"+tt.pathID, "", tt.pathID)
			rec := httptest.NewRecorder()
			h.Delete(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)

			if tt.wantErrKey {
				body := decodeErrResp(t, rec)
				assert.NotEmpty(t, body["error"])
			}
			svc.AssertExpectations(t)
		})
	}
}

func TestTenantHandler_List(t *testing.T) {
	tests := []struct {
		name       string
		setupSvc   func(s *mockTenantSvc)
		wantStatus int
		wantLen    int
		wantErrKey bool
	}{
		{
			name: "success - 200 with array",
			setupSvc: func(s *mockTenantSvc) {
				s.On("List", mock.Anything).
					Return([]tenant.Tenant{
						{Name: "Tenant A"},
						{Name: "Tenant B"},
					}, nil).Once()
			},
			wantStatus: http.StatusOK,
			wantLen:    2,
		},
		{
			name: "service error - 500",
			setupSvc: func(s *mockTenantSvc) {
				s.On("List", mock.Anything).
					Return(nil, errors.New("list failed")).Once()
			},
			wantStatus: http.StatusInternalServerError,
			wantErrKey: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &mockTenantSvc{}
			tt.setupSvc(svc)
			log := loggermock.NewMockLogger(t)

			h := tenant.NewHandler(svc, log)
			req := newHandlerRequest(http.MethodGet, "/tenants", "", "")
			rec := httptest.NewRecorder()
			h.List(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)

			if tt.wantLen > 0 {
				var resp []tenant.Tenant
				require.NoError(t, json.NewDecoder(rec.Body).Decode(&resp))
				assert.Len(t, resp, tt.wantLen)
			}
			if tt.wantErrKey {
				body := decodeErrResp(t, rec)
				assert.NotEmpty(t, body["error"])
			}
			svc.AssertExpectations(t)
		})
	}
}
