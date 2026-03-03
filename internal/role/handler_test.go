package role_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Abhishek2095/interview/internal/role"
	"github.com/Abhishek2095/interview/pkg/logger/loggermock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// ---------------------------------------------------------------------------
// mockRoleSvc — inline implementation of role.RoleService
// ---------------------------------------------------------------------------

type mockRoleSvc struct {
	createFn       func(ctx context.Context, r *role.Role) error
	getByIDFn      func(ctx context.Context, id uint) (*role.Role, error)
	updateFn       func(ctx context.Context, r *role.Role) error
	deleteFn       func(ctx context.Context, id uint) error
	listFn         func(ctx context.Context) ([]role.Role, error)
	addAccessFn    func(ctx context.Context, a *role.RoleAccess) error
	removeAccessFn func(ctx context.Context, roleID, accessID uint, accessType role.AccessType) error
	getAccessFn    func(ctx context.Context, roleID uint) ([]role.RoleAccess, error)
}

func (m *mockRoleSvc) Create(ctx context.Context, r *role.Role) error {
	return m.createFn(ctx, r)
}
func (m *mockRoleSvc) GetByID(ctx context.Context, id uint) (*role.Role, error) {
	return m.getByIDFn(ctx, id)
}
func (m *mockRoleSvc) Update(ctx context.Context, r *role.Role) error {
	return m.updateFn(ctx, r)
}
func (m *mockRoleSvc) Delete(ctx context.Context, id uint) error {
	return m.deleteFn(ctx, id)
}
func (m *mockRoleSvc) List(ctx context.Context) ([]role.Role, error) {
	return m.listFn(ctx)
}
func (m *mockRoleSvc) AddAccess(ctx context.Context, a *role.RoleAccess) error {
	return m.addAccessFn(ctx, a)
}
func (m *mockRoleSvc) RemoveAccess(ctx context.Context, roleID, accessID uint, accessType role.AccessType) error {
	return m.removeAccessFn(ctx, roleID, accessID, accessType)
}
func (m *mockRoleSvc) GetAccess(ctx context.Context, roleID uint) ([]role.RoleAccess, error) {
	return m.getAccessFn(ctx, roleID)
}

// noopSvc returns a *mockRoleSvc with every method being a safe no-op. Tests
// override only the function(s) relevant to the scenario under test.
func noopSvc() *mockRoleSvc {
	return &mockRoleSvc{
		createFn:       func(_ context.Context, _ *role.Role) error { return nil },
		getByIDFn:      func(_ context.Context, _ uint) (*role.Role, error) { return nil, nil },
		updateFn:       func(_ context.Context, _ *role.Role) error { return nil },
		deleteFn:       func(_ context.Context, _ uint) error { return nil },
		listFn:         func(_ context.Context) ([]role.Role, error) { return nil, nil },
		addAccessFn:    func(_ context.Context, _ *role.RoleAccess) error { return nil },
		removeAccessFn: func(_ context.Context, _, _ uint, _ role.AccessType) error { return nil },
		getAccessFn:    func(_ context.Context, _ uint) ([]role.RoleAccess, error) { return nil, nil },
	}
}

// newHandler builds a Handler backed by svc and a fresh mock logger.
func newHandler(t *testing.T, svc role.RoleService) *role.Handler {
	t.Helper()
	log := loggermock.NewMockLogger(t)
	return role.NewHandler(svc, log)
}

// newMux wires a Handler into an http.ServeMux that mirrors the conventional
// route shapes used in the project and returns the mux together with the
// handler so individual test functions can also call handler methods directly
// on a recorder.
func newMux(h *role.Handler) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /roles", h.Create)
	mux.HandleFunc("GET /roles", h.List)
	mux.HandleFunc("GET /roles/{id}", h.Get)
	mux.HandleFunc("PUT /roles/{id}", h.Update)
	mux.HandleFunc("DELETE /roles/{id}", h.Delete)
	mux.HandleFunc("POST /roles/{id}/access", h.AddAccess)
	mux.HandleFunc("DELETE /roles/{id}/access", h.RemoveAccess)
	mux.HandleFunc("GET /roles/{id}/access", h.GetAccess)
	return mux
}

// jsonBody is a helper that serialises v into a *bytes.Buffer for use as an
// HTTP request body.
func jsonBody(t *testing.T, v any) *bytes.Buffer {
	t.Helper()
	b, err := json.Marshal(v)
	require.NoError(t, err)
	return bytes.NewBuffer(b)
}

// decodeErrResponse decodes the standard {"error":"..."} response shape.
func decodeErrResponse(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var body struct {
		Error string `json:"error"`
	}
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&body))
	return body.Error
}

// ---------------------------------------------------------------------------
// TestRoleHandler_Create
// ---------------------------------------------------------------------------

func TestRoleHandler_Create(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		setupSvc   func(svc *mockRoleSvc)
		wantStatus int
	}{
		{
			name: "201 created",
			body: `{"name":"admin","tenant_id":1}`,
			setupSvc: func(svc *mockRoleSvc) {
				svc.createFn = func(_ context.Context, _ *role.Role) error { return nil }
			},
			wantStatus: http.StatusCreated,
		},
		{
			name:       "400 bad JSON",
			body:       `{bad json`,
			setupSvc:   func(_ *mockRoleSvc) {},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "400 service error",
			body: `{"name":"admin","tenant_id":1}`,
			setupSvc: func(svc *mockRoleSvc) {
				svc.createFn = func(_ context.Context, _ *role.Role) error {
					return errors.New("validation failed")
				}
			},
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := noopSvc()
			tt.setupSvc(svc)
			h := newHandler(t, svc)
			mux := newMux(h)

			req := httptest.NewRequest(http.MethodPost, "/roles", bytes.NewBufferString(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)
		})
	}
}

// ---------------------------------------------------------------------------
// TestRoleHandler_Get
// ---------------------------------------------------------------------------

func TestRoleHandler_Get(t *testing.T) {
	wantRole := &role.Role{Name: "admin", TenantID: 1}
	wantRole.ID = 1

	tests := []struct {
		name       string
		path       string
		setupSvc   func(svc *mockRoleSvc)
		wantStatus int
	}{
		{
			name: "200 found",
			path: "/roles/1",
			setupSvc: func(svc *mockRoleSvc) {
				svc.getByIDFn = func(_ context.Context, _ uint) (*role.Role, error) {
					return wantRole, nil
				}
			},
			wantStatus: http.StatusOK,
		},
		{
			name:       "400 bad id",
			path:       "/roles/abc",
			setupSvc:   func(_ *mockRoleSvc) {},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "404 not found",
			path: "/roles/99",
			setupSvc: func(svc *mockRoleSvc) {
				svc.getByIDFn = func(_ context.Context, _ uint) (*role.Role, error) {
					return nil, gorm.ErrRecordNotFound
				}
			},
			wantStatus: http.StatusNotFound,
		},
		{
			name: "500 internal error",
			path: "/roles/1",
			setupSvc: func(svc *mockRoleSvc) {
				svc.getByIDFn = func(_ context.Context, _ uint) (*role.Role, error) {
					return nil, errors.New("connection error")
				}
			},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := noopSvc()
			tt.setupSvc(svc)
			h := newHandler(t, svc)
			mux := newMux(h)

			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)
		})
	}
}

// ---------------------------------------------------------------------------
// TestRoleHandler_Update
// ---------------------------------------------------------------------------

func TestRoleHandler_Update(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		body       string
		setupSvc   func(svc *mockRoleSvc)
		wantStatus int
	}{
		{
			name: "200 updated",
			path: "/roles/1",
			body: `{"name":"editor","tenant_id":1}`,
			setupSvc: func(svc *mockRoleSvc) {
				svc.updateFn = func(_ context.Context, _ *role.Role) error { return nil }
			},
			wantStatus: http.StatusOK,
		},
		{
			name:       "400 bad id",
			path:       "/roles/abc",
			body:       `{"name":"editor","tenant_id":1}`,
			setupSvc:   func(_ *mockRoleSvc) {},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "400 bad JSON",
			path: "/roles/1",
			body: `{bad`,
			setupSvc: func(_ *mockRoleSvc) {
				// handler should return before calling service
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "404 record not found",
			path: "/roles/1",
			body: `{"name":"editor","tenant_id":1}`,
			setupSvc: func(svc *mockRoleSvc) {
				svc.updateFn = func(_ context.Context, _ *role.Role) error {
					return gorm.ErrRecordNotFound
				}
			},
			wantStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := noopSvc()
			tt.setupSvc(svc)
			h := newHandler(t, svc)
			mux := newMux(h)

			req := httptest.NewRequest(http.MethodPut, tt.path, bytes.NewBufferString(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)
		})
	}
}

// ---------------------------------------------------------------------------
// TestRoleHandler_Delete
// ---------------------------------------------------------------------------

func TestRoleHandler_Delete(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		setupSvc   func(svc *mockRoleSvc)
		wantStatus int
	}{
		{
			name: "204 no content",
			path: "/roles/1",
			setupSvc: func(svc *mockRoleSvc) {
				svc.deleteFn = func(_ context.Context, _ uint) error { return nil }
			},
			wantStatus: http.StatusNoContent,
		},
		{
			name:       "400 bad id",
			path:       "/roles/xyz",
			setupSvc:   func(_ *mockRoleSvc) {},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "500 service error",
			path: "/roles/1",
			setupSvc: func(svc *mockRoleSvc) {
				svc.deleteFn = func(_ context.Context, _ uint) error {
					return errors.New("delete failed")
				}
			},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := noopSvc()
			tt.setupSvc(svc)
			h := newHandler(t, svc)
			mux := newMux(h)

			req := httptest.NewRequest(http.MethodDelete, tt.path, nil)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)
		})
	}
}

// ---------------------------------------------------------------------------
// TestRoleHandler_List
// ---------------------------------------------------------------------------

func TestRoleHandler_List(t *testing.T) {
	roles := []role.Role{
		{Name: "admin", TenantID: 1},
		{Name: "viewer", TenantID: 1},
	}

	tests := []struct {
		name       string
		setupSvc   func(svc *mockRoleSvc)
		wantStatus int
		wantCount  int
	}{
		{
			name: "200 with roles",
			setupSvc: func(svc *mockRoleSvc) {
				svc.listFn = func(_ context.Context) ([]role.Role, error) { return roles, nil }
			},
			wantStatus: http.StatusOK,
			wantCount:  2,
		},
		{
			name: "500 error",
			setupSvc: func(svc *mockRoleSvc) {
				svc.listFn = func(_ context.Context) ([]role.Role, error) {
					return nil, errors.New("db error")
				}
			},
			wantStatus: http.StatusInternalServerError,
			wantCount:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := noopSvc()
			tt.setupSvc(svc)
			h := newHandler(t, svc)
			mux := newMux(h)

			req := httptest.NewRequest(http.MethodGet, "/roles", nil)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)
			if tt.wantStatus == http.StatusOK {
				var got []role.Role
				require.NoError(t, json.NewDecoder(rec.Body).Decode(&got))
				assert.Len(t, got, tt.wantCount)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// TestRoleHandler_AddAccess
// ---------------------------------------------------------------------------

func TestRoleHandler_AddAccess(t *testing.T) {
	type accessBody struct {
		AccessID   uint   `json:"access_id"`
		AccessType string `json:"access_type"`
	}

	tests := []struct {
		name       string
		path       string
		body       string
		setupSvc   func(svc *mockRoleSvc)
		wantStatus int
	}{
		{
			name: "201 created",
			path: "/roles/1/access",
			body: `{"access_id":2,"access_type":"permission"}`,
			setupSvc: func(svc *mockRoleSvc) {
				svc.addAccessFn = func(_ context.Context, a *role.RoleAccess) error {
					// Verify the handler injected the path role_id
					assert.Equal(t, uint(1), a.RoleID)
					assert.Equal(t, uint(2), a.AccessID)
					assert.Equal(t, role.AccessTypePermission, a.AccessType)
					return nil
				}
			},
			wantStatus: http.StatusCreated,
		},
		{
			name:       "400 bad id",
			path:       "/roles/abc/access",
			body:       `{"access_id":2,"access_type":"permission"}`,
			setupSvc:   func(_ *mockRoleSvc) {},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "400 bad JSON",
			path:       "/roles/1/access",
			body:       `{bad`,
			setupSvc:   func(_ *mockRoleSvc) {},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "400 service error",
			path: "/roles/1/access",
			body: `{"access_id":2,"access_type":"permission"}`,
			setupSvc: func(svc *mockRoleSvc) {
				svc.addAccessFn = func(_ context.Context, _ *role.RoleAccess) error {
					return errors.New("validation failed")
				}
			},
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := noopSvc()
			tt.setupSvc(svc)
			h := newHandler(t, svc)
			mux := newMux(h)

			req := httptest.NewRequest(http.MethodPost, tt.path, bytes.NewBufferString(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)
		})
	}
}

// ---------------------------------------------------------------------------
// TestRoleHandler_RemoveAccess
// ---------------------------------------------------------------------------

func TestRoleHandler_RemoveAccess(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		body       string
		setupSvc   func(svc *mockRoleSvc)
		wantStatus int
	}{
		{
			name: "204 no content",
			path: "/roles/1/access",
			body: `{"access_id":2,"access_type":"permission"}`,
			setupSvc: func(svc *mockRoleSvc) {
				svc.removeAccessFn = func(_ context.Context, roleID, accessID uint, at role.AccessType) error {
					assert.Equal(t, uint(1), roleID)
					assert.Equal(t, uint(2), accessID)
					assert.Equal(t, role.AccessTypePermission, at)
					return nil
				}
			},
			wantStatus: http.StatusNoContent,
		},
		{
			name:       "400 bad id",
			path:       "/roles/abc/access",
			body:       `{"access_id":2,"access_type":"permission"}`,
			setupSvc:   func(_ *mockRoleSvc) {},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "400 bad JSON",
			path:       "/roles/1/access",
			body:       `{bad`,
			setupSvc:   func(_ *mockRoleSvc) {},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "500 service error",
			path: "/roles/1/access",
			body: `{"access_id":2,"access_type":"permission"}`,
			setupSvc: func(svc *mockRoleSvc) {
				svc.removeAccessFn = func(_ context.Context, _, _ uint, _ role.AccessType) error {
					return errors.New("remove failed")
				}
			},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := noopSvc()
			tt.setupSvc(svc)
			h := newHandler(t, svc)
			mux := newMux(h)

			req := httptest.NewRequest(http.MethodDelete, tt.path, bytes.NewBufferString(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)
		})
	}
}

// ---------------------------------------------------------------------------
// TestRoleHandler_GetAccess
// ---------------------------------------------------------------------------

func TestRoleHandler_GetAccess(t *testing.T) {
	accesses := []role.RoleAccess{
		{RoleID: 1, AccessID: 10, AccessType: role.AccessTypePermission},
		{RoleID: 1, AccessID: 20, AccessType: role.AccessTypeRole},
	}

	tests := []struct {
		name       string
		path       string
		setupSvc   func(svc *mockRoleSvc)
		wantStatus int
		wantCount  int
	}{
		{
			name: "200 with array",
			path: "/roles/1/access",
			setupSvc: func(svc *mockRoleSvc) {
				svc.getAccessFn = func(_ context.Context, roleID uint) ([]role.RoleAccess, error) {
					assert.Equal(t, uint(1), roleID)
					return accesses, nil
				}
			},
			wantStatus: http.StatusOK,
			wantCount:  2,
		},
		{
			name:       "400 bad id",
			path:       "/roles/abc/access",
			setupSvc:   func(_ *mockRoleSvc) {},
			wantStatus: http.StatusBadRequest,
			wantCount:  0,
		},
		{
			name: "500 error",
			path: "/roles/1/access",
			setupSvc: func(svc *mockRoleSvc) {
				svc.getAccessFn = func(_ context.Context, _ uint) ([]role.RoleAccess, error) {
					return nil, errors.New("db error")
				}
			},
			wantStatus: http.StatusInternalServerError,
			wantCount:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := noopSvc()
			tt.setupSvc(svc)
			h := newHandler(t, svc)
			mux := newMux(h)

			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)
			if tt.wantStatus == http.StatusOK {
				var got []role.RoleAccess
				require.NoError(t, json.NewDecoder(rec.Body).Decode(&got))
				assert.Len(t, got, tt.wantCount)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// Additional edge-case: error response body shape
// ---------------------------------------------------------------------------

func TestRoleHandler_ErrorBodyShape(t *testing.T) {
	svc := noopSvc()
	svc.getByIDFn = func(_ context.Context, _ uint) (*role.Role, error) {
		return nil, gorm.ErrRecordNotFound
	}
	h := newHandler(t, svc)
	mux := newMux(h)

	req := httptest.NewRequest(http.MethodGet, "/roles/999", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
	errMsg := decodeErrResponse(t, rec)
	assert.NotEmpty(t, errMsg)
}
