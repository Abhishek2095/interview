package rolemap_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Abhishek2095/interview/internal/rolemap"
	"github.com/Abhishek2095/interview/pkg/logger/loggermock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// -------------------------------------------------------------------------
// mockRoleMapSvc – inline implementation of rolemap.RoleMapService
// -------------------------------------------------------------------------

type mockRoleMapSvc struct {
	// Assign
	assignErr error

	// Revoke
	revokeErr error

	// GetByUserID
	getByUserIDResult []rolemap.RoleMap
	getByUserIDErr    error

	// GetByRoleID
	getByRoleIDResult []rolemap.RoleMap
	getByRoleIDErr    error
}

func (m *mockRoleMapSvc) Assign(_ context.Context, _ *rolemap.RoleMap) error {
	return m.assignErr
}

func (m *mockRoleMapSvc) Revoke(_ context.Context, _, _ uint) error {
	return m.revokeErr
}

func (m *mockRoleMapSvc) GetByUserID(_ context.Context, _ uint) ([]rolemap.RoleMap, error) {
	return m.getByUserIDResult, m.getByUserIDErr
}

func (m *mockRoleMapSvc) GetByRoleID(_ context.Context, _ uint) ([]rolemap.RoleMap, error) {
	return m.getByRoleIDResult, m.getByRoleIDErr
}

// -------------------------------------------------------------------------
// helpers
// -------------------------------------------------------------------------

func newHandler(t *testing.T, svc rolemap.RoleMapService) *rolemap.Handler {
	t.Helper()
	log := loggermock.NewMockLogger(t)
	return rolemap.NewHandler(svc, log)
}

// -------------------------------------------------------------------------
// TestRoleMapHandler_Assign
// -------------------------------------------------------------------------

func TestRoleMapHandler_Assign(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		svcErr     error
		wantStatus int
	}{
		{
			name:       `valid JSON {"user_id":1,"role_id":2} – 201`,
			body:       `{"user_id":1,"role_id":2}`,
			wantStatus: http.StatusCreated,
		},
		{
			name:       "bad JSON – 400",
			body:       `{not valid json`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "service error – 400",
			body:       `{"user_id":1,"role_id":2}`,
			svcErr:     errors.New("assign failed"),
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &mockRoleMapSvc{assignErr: tt.svcErr}
			h := newHandler(t, svc)

			req := httptest.NewRequest(http.MethodPost, "/rolemaps", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			h.Assign(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)

			if tt.wantStatus == http.StatusCreated {
				var rm rolemap.RoleMap
				require.NoError(t, json.NewDecoder(rec.Body).Decode(&rm))
			} else {
				var resp map[string]string
				require.NoError(t, json.NewDecoder(rec.Body).Decode(&resp))
				assert.NotEmpty(t, resp["error"])
			}
		})
	}
}

// -------------------------------------------------------------------------
// TestRoleMapHandler_Revoke
// -------------------------------------------------------------------------

func TestRoleMapHandler_Revoke(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		svcErr     error
		wantStatus int
	}{
		{
			name:       `valid JSON {"user_id":1,"role_id":2} – 204`,
			body:       `{"user_id":1,"role_id":2}`,
			wantStatus: http.StatusNoContent,
		},
		{
			name:       "bad JSON – 400",
			body:       `{not valid json`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "service error – 500",
			body:       `{"user_id":1,"role_id":2}`,
			svcErr:     errors.New("revoke failed"),
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &mockRoleMapSvc{revokeErr: tt.svcErr}
			h := newHandler(t, svc)

			req := httptest.NewRequest(http.MethodDelete, "/rolemaps", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			h.Revoke(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)

			// 204 No Content has no body.
			if tt.wantStatus != http.StatusNoContent {
				var resp map[string]string
				require.NoError(t, json.NewDecoder(rec.Body).Decode(&resp))
				assert.NotEmpty(t, resp["error"])
			}
		})
	}
}

// -------------------------------------------------------------------------
// TestRoleMapHandler_GetByUser
// -------------------------------------------------------------------------

func TestRoleMapHandler_GetByUser(t *testing.T) {
	roleMaps := []rolemap.RoleMap{
		{UserID: 1, RoleID: 10},
		{UserID: 1, RoleID: 20},
	}

	tests := []struct {
		name         string
		pathUserID   string
		svcResult    []rolemap.RoleMap
		svcErr       error
		wantStatus   int
		wantArrayLen int
	}{
		{
			name:         "valid user_id=1 – 200 with array",
			pathUserID:   "1",
			svcResult:    roleMaps,
			wantStatus:   http.StatusOK,
			wantArrayLen: 2,
		},
		{
			name:       "bad user_id (non-numeric) – 400",
			pathUserID: "abc",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "service error – 500",
			pathUserID: "1",
			svcErr:     errors.New("internal error"),
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &mockRoleMapSvc{
				getByUserIDResult: tt.svcResult,
				getByUserIDErr:    tt.svcErr,
			}
			h := newHandler(t, svc)

			req := httptest.NewRequest(http.MethodGet, "/users/"+tt.pathUserID+"/rolemaps", nil)
			req.SetPathValue("user_id", tt.pathUserID)
			rec := httptest.NewRecorder()

			h.GetByUser(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)

			if tt.wantStatus == http.StatusOK {
				var result []rolemap.RoleMap
				require.NoError(t, json.NewDecoder(rec.Body).Decode(&result))
				assert.Len(t, result, tt.wantArrayLen)
			} else {
				var resp map[string]string
				require.NoError(t, json.NewDecoder(rec.Body).Decode(&resp))
				assert.NotEmpty(t, resp["error"])
			}
		})
	}
}

// -------------------------------------------------------------------------
// TestRoleMapHandler_GetByRole
// -------------------------------------------------------------------------

func TestRoleMapHandler_GetByRole(t *testing.T) {
	roleMaps := []rolemap.RoleMap{
		{UserID: 100, RoleID: 2},
		{UserID: 200, RoleID: 2},
		{UserID: 300, RoleID: 2},
	}

	tests := []struct {
		name         string
		pathRoleID   string
		svcResult    []rolemap.RoleMap
		svcErr       error
		wantStatus   int
		wantArrayLen int
	}{
		{
			name:         "valid role_id=2 – 200 with array",
			pathRoleID:   "2",
			svcResult:    roleMaps,
			wantStatus:   http.StatusOK,
			wantArrayLen: 3,
		},
		{
			name:       "bad role_id (non-numeric) – 400",
			pathRoleID: "xyz",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "service error – 500",
			pathRoleID: "2",
			svcErr:     errors.New("internal error"),
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &mockRoleMapSvc{
				getByRoleIDResult: tt.svcResult,
				getByRoleIDErr:    tt.svcErr,
			}
			h := newHandler(t, svc)

			req := httptest.NewRequest(http.MethodGet, "/roles/"+tt.pathRoleID+"/rolemaps", nil)
			req.SetPathValue("role_id", tt.pathRoleID)
			rec := httptest.NewRecorder()

			h.GetByRole(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)

			if tt.wantStatus == http.StatusOK {
				var result []rolemap.RoleMap
				require.NoError(t, json.NewDecoder(rec.Body).Decode(&result))
				assert.Len(t, result, tt.wantArrayLen)
			} else {
				var resp map[string]string
				require.NoError(t, json.NewDecoder(rec.Body).Decode(&resp))
				assert.NotEmpty(t, resp["error"])
			}
		})
	}
}
