package user_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Abhishek2095/interview/internal/user"
	"github.com/Abhishek2095/interview/pkg/logger/loggermock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// ---------------------------------------------------------------------------
// Inline mock for UserService
// ---------------------------------------------------------------------------

type mockUserSvc struct {
	createFn  func(ctx context.Context, u *user.User) error
	getByIDFn func(ctx context.Context, id uint) (*user.User, error)
	updateFn  func(ctx context.Context, u *user.User) error
	deleteFn  func(ctx context.Context, id uint) error
	listFn    func(ctx context.Context) ([]user.User, error)
}

func (m *mockUserSvc) Create(ctx context.Context, u *user.User) error {
	return m.createFn(ctx, u)
}

func (m *mockUserSvc) GetByID(ctx context.Context, id uint) (*user.User, error) {
	return m.getByIDFn(ctx, id)
}

func (m *mockUserSvc) Update(ctx context.Context, u *user.User) error {
	return m.updateFn(ctx, u)
}

func (m *mockUserSvc) Delete(ctx context.Context, id uint) error {
	return m.deleteFn(ctx, id)
}

func (m *mockUserSvc) List(ctx context.Context) ([]user.User, error) {
	return m.listFn(ctx)
}

// ---------------------------------------------------------------------------
// helpers
// ---------------------------------------------------------------------------

// newHandlerWithSvc wires a Handler backed by the provided mockUserSvc.  A
// loggermock.MockLogger is also created (no expectations expected, so testify
// will assert that no unexpected calls were made after the test).
func newHandlerWithSvc(t *testing.T, svc *mockUserSvc) *user.Handler {
	t.Helper()
	mockLog := loggermock.NewMockLogger(t)
	return user.NewHandler(svc, mockLog)
}

// newRequest builds an httptest.Request whose path variables are registered
// with the standard-library pattern router so that r.PathValue works correctly
// inside the handler.
func newRequest(t *testing.T, method, path, body string, pathPattern string, pathVars map[string]string) *http.Request {
	t.Helper()

	var reqBody *strings.Reader
	if body != "" {
		reqBody = strings.NewReader(body)
	} else {
		reqBody = strings.NewReader("")
	}

	req := httptest.NewRequest(method, path, reqBody)
	if len(pathVars) == 0 {
		return req
	}

	// Register the pattern on a temporary mux and serve the request through it
	// so that the path values are injected into the request's context.
	mux := http.NewServeMux()
	var captured *http.Request
	mux.HandleFunc(pathPattern, func(w http.ResponseWriter, r *http.Request) {
		captured = r
	})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	require.NotNil(t, captured, "route %q did not match path %q", pathPattern, path)
	return captured
}

// decodeJSON is a small helper that decodes the recorder body into v.
func decodeJSON(t *testing.T, rec *httptest.ResponseRecorder, v any) {
	t.Helper()
	require.NoError(t, json.NewDecoder(rec.Body).Decode(v))
}

// ---------------------------------------------------------------------------
// TestUserHandler_Create
// ---------------------------------------------------------------------------

func TestUserHandler_Create(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		svc        *mockUserSvc
		wantStatus int
	}{
		{
			name: "201 success",
			body: `{"name":"Alice","tenant_id":1}`,
			svc: &mockUserSvc{
				createFn: func(_ context.Context, _ *user.User) error { return nil },
			},
			wantStatus: http.StatusCreated,
		},
		{
			name:       "400 bad JSON",
			body:       `{not valid json`,
			svc:        &mockUserSvc{},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "400 service error",
			body: `{"name":"","tenant_id":0}`,
			svc: &mockUserSvc{
				createFn: func(_ context.Context, _ *user.User) error { return errors.New("validation failed") },
			},
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newHandlerWithSvc(t, tt.svc)

			req := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(tt.body))
			rec := httptest.NewRecorder()
			h.Create(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)

			if tt.wantStatus == http.StatusCreated {
				var u user.User
				decodeJSON(t, rec, &u)
				assert.Equal(t, "Alice", u.Name)
			} else {
				var resp map[string]string
				decodeJSON(t, rec, &resp)
				assert.NotEmpty(t, resp["error"])
			}
		})
	}
}

// ---------------------------------------------------------------------------
// TestUserHandler_Get
// ---------------------------------------------------------------------------

func TestUserHandler_Get(t *testing.T) {
	wantUser := &user.User{Name: "Alice", TenantID: 1}

	tests := []struct {
		name       string
		path       string
		idParam    string
		svc        *mockUserSvc
		wantStatus int
	}{
		{
			name:    "200 success",
			path:    "/users/1",
			idParam: "1",
			svc: &mockUserSvc{
				getByIDFn: func(_ context.Context, _ uint) (*user.User, error) { return wantUser, nil },
			},
			wantStatus: http.StatusOK,
		},
		{
			name:       "400 bad id",
			path:       "/users/abc",
			idParam:    "abc",
			svc:        &mockUserSvc{},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:    "404 not found",
			path:    "/users/99",
			idParam: "99",
			svc: &mockUserSvc{
				getByIDFn: func(_ context.Context, _ uint) (*user.User, error) {
					return nil, gorm.ErrRecordNotFound
				},
			},
			wantStatus: http.StatusNotFound,
		},
		{
			name:    "500 other error",
			path:    "/users/2",
			idParam: "2",
			svc: &mockUserSvc{
				getByIDFn: func(_ context.Context, _ uint) (*user.User, error) {
					return nil, errors.New("internal error")
				},
			},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newHandlerWithSvc(t, tt.svc)

			req := newRequest(t, http.MethodGet, tt.path, "", "GET /users/{id}", map[string]string{"id": tt.idParam})
			rec := httptest.NewRecorder()
			h.Get(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)

			var resp map[string]any
			decodeJSON(t, rec, &resp)

			if tt.wantStatus == http.StatusOK {
				assert.Equal(t, "Alice", resp["name"])
			} else {
				assert.NotEmpty(t, resp["error"])
			}
		})
	}
}

// ---------------------------------------------------------------------------
// TestUserHandler_Update
// ---------------------------------------------------------------------------

func TestUserHandler_Update(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		idParam    string
		body       string
		svc        *mockUserSvc
		wantStatus int
	}{
		{
			name:    "200 success",
			path:    "/users/1",
			idParam: "1",
			body:    `{"name":"Alice Updated","tenant_id":1}`,
			svc: &mockUserSvc{
				updateFn: func(_ context.Context, _ *user.User) error { return nil },
			},
			wantStatus: http.StatusOK,
		},
		{
			name:       "400 bad id",
			path:       "/users/xyz",
			idParam:    "xyz",
			body:       `{"name":"Alice","tenant_id":1}`,
			svc:        &mockUserSvc{},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:    "400 bad JSON",
			path:    "/users/1",
			idParam: "1",
			body:    `{broken`,
			svc:     &mockUserSvc{},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:    "404 not found",
			path:    "/users/5",
			idParam: "5",
			body:    `{"name":"Alice","tenant_id":1}`,
			svc: &mockUserSvc{
				updateFn: func(_ context.Context, _ *user.User) error { return gorm.ErrRecordNotFound },
			},
			wantStatus: http.StatusNotFound,
		},
		{
			name:    "400 validation error",
			path:    "/users/3",
			idParam: "3",
			body:    `{"name":"Alice","tenant_id":1}`,
			svc: &mockUserSvc{
				updateFn: func(_ context.Context, _ *user.User) error { return errors.New("validation failed") },
			},
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newHandlerWithSvc(t, tt.svc)

			req := newRequest(t, http.MethodPut, tt.path, tt.body, "PUT /users/{id}", map[string]string{"id": tt.idParam})
			rec := httptest.NewRecorder()
			h.Update(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)

			var resp map[string]any
			decodeJSON(t, rec, &resp)

			if tt.wantStatus == http.StatusOK {
				assert.Equal(t, "Alice Updated", resp["name"])
			} else {
				assert.NotEmpty(t, resp["error"])
			}
		})
	}
}

// ---------------------------------------------------------------------------
// TestUserHandler_Delete
// ---------------------------------------------------------------------------

func TestUserHandler_Delete(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		idParam    string
		svc        *mockUserSvc
		wantStatus int
	}{
		{
			name:    "204 success",
			path:    "/users/1",
			idParam: "1",
			svc: &mockUserSvc{
				deleteFn: func(_ context.Context, _ uint) error { return nil },
			},
			wantStatus: http.StatusNoContent,
		},
		{
			name:       "400 bad id",
			path:       "/users/nope",
			idParam:    "nope",
			svc:        &mockUserSvc{},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:    "500 service error",
			path:    "/users/2",
			idParam: "2",
			svc: &mockUserSvc{
				deleteFn: func(_ context.Context, _ uint) error { return errors.New("db error") },
			},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newHandlerWithSvc(t, tt.svc)

			req := newRequest(t, http.MethodDelete, tt.path, "", "DELETE /users/{id}", map[string]string{"id": tt.idParam})
			rec := httptest.NewRecorder()
			h.Delete(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)

			// 204 has no body; all other codes return a JSON error.
			if tt.wantStatus != http.StatusNoContent {
				var resp map[string]string
				decodeJSON(t, rec, &resp)
				assert.NotEmpty(t, resp["error"])
			}
		})
	}
}

// ---------------------------------------------------------------------------
// TestUserHandler_List
// ---------------------------------------------------------------------------

func TestUserHandler_List(t *testing.T) {
	allUsers := []user.User{
		{Name: "Alice", TenantID: 1},
		{Name: "Bob", TenantID: 2},
	}

	tests := []struct {
		name       string
		svc        *mockUserSvc
		wantStatus int
		wantLen    int
	}{
		{
			name: "200 with array",
			svc: &mockUserSvc{
				listFn: func(_ context.Context) ([]user.User, error) { return allUsers, nil },
			},
			wantStatus: http.StatusOK,
			wantLen:    2,
		},
		{
			name: "500 error",
			svc: &mockUserSvc{
				listFn: func(_ context.Context) ([]user.User, error) { return nil, errors.New("list failed") },
			},
			wantStatus: http.StatusInternalServerError,
			wantLen:    0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newHandlerWithSvc(t, tt.svc)

			req := httptest.NewRequest(http.MethodGet, "/users", nil)
			rec := httptest.NewRecorder()
			h.List(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)

			if tt.wantStatus == http.StatusOK {
				var users []user.User
				decodeJSON(t, rec, &users)
				assert.Len(t, users, tt.wantLen)
			} else {
				var resp map[string]string
				decodeJSON(t, rec, &resp)
				assert.NotEmpty(t, resp["error"])
			}
		})
	}
}
