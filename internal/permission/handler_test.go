package permission_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/Abhishek2095/interview/internal/permission"
	"github.com/Abhishek2095/interview/pkg/logger/loggermock"
)

// ---------------------------------------------------------------------------
// mockPermSvc — inline mock for PermissionService
// ---------------------------------------------------------------------------

type mockPermSvc struct {
	createFn   func(ctx context.Context, p *permission.Permission) error
	getByIDFn  func(ctx context.Context, id uint) (*permission.Permission, error)
	getByIDsFn func(ctx context.Context, ids []uint) ([]permission.Permission, error)
	updateFn   func(ctx context.Context, p *permission.Permission) error
	deleteFn   func(ctx context.Context, id uint) error
	listFn     func(ctx context.Context) ([]permission.Permission, error)
}

func (m *mockPermSvc) Create(ctx context.Context, p *permission.Permission) error {
	return m.createFn(ctx, p)
}

func (m *mockPermSvc) GetByID(ctx context.Context, id uint) (*permission.Permission, error) {
	return m.getByIDFn(ctx, id)
}

func (m *mockPermSvc) GetByIDs(ctx context.Context, ids []uint) ([]permission.Permission, error) {
	return m.getByIDsFn(ctx, ids)
}

func (m *mockPermSvc) Update(ctx context.Context, p *permission.Permission) error {
	return m.updateFn(ctx, p)
}

func (m *mockPermSvc) Delete(ctx context.Context, id uint) error {
	return m.deleteFn(ctx, id)
}

func (m *mockPermSvc) List(ctx context.Context) ([]permission.Permission, error) {
	return m.listFn(ctx)
}

// ---------------------------------------------------------------------------
// helpers
// ---------------------------------------------------------------------------

// newMux builds a *http.ServeMux with all permission routes wired up. It
// uses the pattern-based path values available in Go 1.22+.
func newMux(h *permission.Handler) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /permissions", h.Create)
	mux.HandleFunc("GET /permissions/{id}", h.Get)
	mux.HandleFunc("PUT /permissions/{id}", h.Update)
	mux.HandleFunc("DELETE /permissions/{id}", h.Delete)
	mux.HandleFunc("GET /permissions", h.List)
	return mux
}

func mustMarshal(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	require.NoError(t, err)
	return b
}

// ---------------------------------------------------------------------------
// TestPermissionHandler_Create
// ---------------------------------------------------------------------------

func TestPermissionHandler_Create(t *testing.T) {
	validBody := []byte(`{"name":"p1","tenant_id":1,"resource_type":"doc","resource_id":"123","access_level":"read"}`)

	tests := []struct {
		name       string
		body       []byte
		svcFn      func(ctx context.Context, p *permission.Permission) error
		wantStatus int
		wantErrKey bool
	}{
		{
			name: "201 valid JSON",
			body: validBody,
			svcFn: func(ctx context.Context, p *permission.Permission) error {
				return nil
			},
			wantStatus: http.StatusCreated,
		},
		{
			name:       "400 bad JSON",
			body:       []byte(`{not-json`),
			svcFn:      nil, // should not be called
			wantStatus: http.StatusBadRequest,
			wantErrKey: true,
		},
		{
			name: "400 service error",
			body: validBody,
			svcFn: func(ctx context.Context, p *permission.Permission) error {
				return errors.New("validation failed")
			},
			wantStatus: http.StatusBadRequest,
			wantErrKey: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			log := loggermock.NewMockLogger(t)
			if tt.svcFn != nil && tt.wantStatus != http.StatusCreated {
				// handler calls log.Error on service error path
				log.EXPECT().Error("create permission", "error", errors.New("validation failed")).Maybe()
			}

			svc := &mockPermSvc{
				createFn: func(ctx context.Context, p *permission.Permission) error {
					if tt.svcFn != nil {
						return tt.svcFn(ctx, p)
					}
					return nil
				},
			}
			h := permission.NewHandler(svc, log)
			mux := newMux(h)

			req := httptest.NewRequest(http.MethodPost, "/permissions", bytes.NewReader(tt.body))
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)
			if tt.wantErrKey {
				var body map[string]string
				require.NoError(t, json.NewDecoder(rec.Body).Decode(&body))
				assert.NotEmpty(t, body["error"])
			}
		})
	}
}

// ---------------------------------------------------------------------------
// TestPermissionHandler_Get
// ---------------------------------------------------------------------------

func TestPermissionHandler_Get(t *testing.T) {
	found := &permission.Permission{
		Name:         "read-doc",
		TenantID:     1,
		ResourceType: "doc",
		ResourceID:   "1",
		AccessLevel:  permission.AccessLevelRead,
	}
	found.ID = 10

	tests := []struct {
		name       string
		pathID     string
		svcFn      func(ctx context.Context, id uint) (*permission.Permission, error)
		wantStatus int
		wantErrKey bool
	}{
		{
			name:   "200 found",
			pathID: "10",
			svcFn: func(ctx context.Context, id uint) (*permission.Permission, error) {
				return found, nil
			},
			wantStatus: http.StatusOK,
		},
		{
			name:       "400 bad id",
			pathID:     "abc",
			svcFn:      nil,
			wantStatus: http.StatusBadRequest,
			wantErrKey: true,
		},
		{
			name:   "404 not found",
			pathID: "99",
			svcFn: func(ctx context.Context, id uint) (*permission.Permission, error) {
				return nil, gorm.ErrRecordNotFound
			},
			wantStatus: http.StatusNotFound,
			wantErrKey: true,
		},
		{
			name:   "500 internal error",
			pathID: "5",
			svcFn: func(ctx context.Context, id uint) (*permission.Permission, error) {
				return nil, errors.New("unexpected db failure")
			},
			wantStatus: http.StatusInternalServerError,
			wantErrKey: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			log := loggermock.NewMockLogger(t)
			if tt.wantStatus == http.StatusInternalServerError {
				log.EXPECT().Error("get permission", "error", errors.New("unexpected db failure")).Once()
			}

			svc := &mockPermSvc{
				getByIDFn: func(ctx context.Context, id uint) (*permission.Permission, error) {
					if tt.svcFn != nil {
						return tt.svcFn(ctx, id)
					}
					return nil, nil
				},
			}
			h := permission.NewHandler(svc, log)
			mux := newMux(h)

			req := httptest.NewRequest(http.MethodGet, "/permissions/"+tt.pathID, nil)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)
			if tt.wantErrKey {
				var body map[string]string
				require.NoError(t, json.NewDecoder(rec.Body).Decode(&body))
				assert.NotEmpty(t, body["error"])
			}
		})
	}
}

// ---------------------------------------------------------------------------
// TestPermissionHandler_Update
// ---------------------------------------------------------------------------

func TestPermissionHandler_Update(t *testing.T) {
	validUpdateBody := mustMarshal(t, map[string]any{
		"name":          "updated",
		"tenant_id":     1,
		"resource_type": "doc",
		"resource_id":   "1",
		"access_level":  "write",
	})

	tests := []struct {
		name       string
		pathID     string
		body       func(t *testing.T) []byte
		svcFn      func(ctx context.Context, p *permission.Permission) error
		wantStatus int
		wantErrKey bool
	}{
		{
			name:   "200 success",
			pathID: "5",
			body:   func(t *testing.T) []byte { return validUpdateBody },
			svcFn: func(ctx context.Context, p *permission.Permission) error {
				return nil
			},
			wantStatus: http.StatusOK,
		},
		{
			name:       "400 bad id",
			pathID:     "xyz",
			body:       func(t *testing.T) []byte { return validUpdateBody },
			svcFn:      nil,
			wantStatus: http.StatusBadRequest,
			wantErrKey: true,
		},
		{
			name:   "400 bad JSON",
			pathID: "5",
			body:   func(t *testing.T) []byte { return []byte(`{bad`) },
			svcFn:  nil,
			wantStatus: http.StatusBadRequest,
			wantErrKey: true,
		},
		{
			name:   "400 service / validation error",
			pathID: "5",
			body:   func(t *testing.T) []byte { return validUpdateBody },
			svcFn: func(ctx context.Context, p *permission.Permission) error {
				return errors.New("validation error")
			},
			wantStatus: http.StatusBadRequest,
			wantErrKey: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			log := loggermock.NewMockLogger(t)
			if tt.wantStatus == http.StatusBadRequest && tt.svcFn != nil && tt.name == "400 service / validation error" {
				log.EXPECT().Error("update permission", "error", errors.New("validation error")).Once()
			}

			svc := &mockPermSvc{
				updateFn: func(ctx context.Context, p *permission.Permission) error {
					if tt.svcFn != nil {
						return tt.svcFn(ctx, p)
					}
					return nil
				},
			}
			h := permission.NewHandler(svc, log)
			mux := newMux(h)

			req := httptest.NewRequest(http.MethodPut, "/permissions/"+tt.pathID, bytes.NewReader(tt.body(t)))
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)
			if tt.wantErrKey {
				var body map[string]string
				require.NoError(t, json.NewDecoder(rec.Body).Decode(&body))
				assert.NotEmpty(t, body["error"])
			}
		})
	}
}

// ---------------------------------------------------------------------------
// TestPermissionHandler_Delete
// ---------------------------------------------------------------------------

func TestPermissionHandler_Delete(t *testing.T) {
	tests := []struct {
		name       string
		pathID     string
		svcFn      func(ctx context.Context, id uint) error
		wantStatus int
		wantErrKey bool
	}{
		{
			name:   "204 success",
			pathID: "3",
			svcFn: func(ctx context.Context, id uint) error {
				return nil
			},
			wantStatus: http.StatusNoContent,
		},
		{
			name:       "400 bad id",
			pathID:     "not-a-number",
			svcFn:      nil,
			wantStatus: http.StatusBadRequest,
			wantErrKey: true,
		},
		{
			name:   "500 service error",
			pathID: "7",
			svcFn: func(ctx context.Context, id uint) error {
				return errors.New("delete failed")
			},
			wantStatus: http.StatusInternalServerError,
			wantErrKey: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			log := loggermock.NewMockLogger(t)
			if tt.wantStatus == http.StatusInternalServerError {
				log.EXPECT().Error("delete permission", "error", errors.New("delete failed")).Once()
			}

			svc := &mockPermSvc{
				deleteFn: func(ctx context.Context, id uint) error {
					if tt.svcFn != nil {
						return tt.svcFn(ctx, id)
					}
					return nil
				},
			}
			h := permission.NewHandler(svc, log)
			mux := newMux(h)

			req := httptest.NewRequest(http.MethodDelete, "/permissions/"+tt.pathID, nil)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)
			if tt.wantErrKey {
				var body map[string]string
				require.NoError(t, json.NewDecoder(rec.Body).Decode(&body))
				assert.NotEmpty(t, body["error"])
			}
		})
	}
}

// ---------------------------------------------------------------------------
// TestPermissionHandler_List
// ---------------------------------------------------------------------------

func TestPermissionHandler_List(t *testing.T) {
	p1 := permission.Permission{Name: "p1", TenantID: 1, ResourceType: "doc", ResourceID: "1", AccessLevel: permission.AccessLevelRead}
	p1.ID = 1
	p2 := permission.Permission{Name: "p2", TenantID: 2, ResourceType: "file", ResourceID: "2", AccessLevel: permission.AccessLevelAdmin}
	p2.ID = 2

	tests := []struct {
		name       string
		svcFn      func(ctx context.Context) ([]permission.Permission, error)
		wantStatus int
		wantLen    int
		wantErrKey bool
	}{
		{
			name: "200 with array",
			svcFn: func(ctx context.Context) ([]permission.Permission, error) {
				return []permission.Permission{p1, p2}, nil
			},
			wantStatus: http.StatusOK,
			wantLen:    2,
		},
		{
			name: "500 service error",
			svcFn: func(ctx context.Context) ([]permission.Permission, error) {
				return nil, errors.New("list failed")
			},
			wantStatus: http.StatusInternalServerError,
			wantErrKey: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			log := loggermock.NewMockLogger(t)
			if tt.wantStatus == http.StatusInternalServerError {
				log.EXPECT().Error("list permissions", "error", errors.New("list failed")).Once()
			}

			svc := &mockPermSvc{listFn: tt.svcFn}
			h := permission.NewHandler(svc, log)
			mux := newMux(h)

			req := httptest.NewRequest(http.MethodGet, "/permissions", nil)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)
			if tt.wantErrKey {
				var body map[string]string
				require.NoError(t, json.NewDecoder(rec.Body).Decode(&body))
				assert.NotEmpty(t, body["error"])
			} else {
				var perms []permission.Permission
				require.NoError(t, json.NewDecoder(rec.Body).Decode(&perms))
				assert.Len(t, perms, tt.wantLen)
			}
		})
	}
}
