package authz_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Abhishek2095/interview/internal/authz"
	"github.com/Abhishek2095/interview/pkg/logger/loggermock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// handlerCheckResponse mirrors the response shapes returned by Handler.Check.
// ---------------------------------------------------------------------------

type handlerCheckResponse struct {
	Allowed bool   `json:"allowed"`
	Error   string `json:"error"`
}

// ---------------------------------------------------------------------------
// newHandlerRequest is a small helper that builds a POST request to /authz/check
// with an application/json content-type and the provided body string.
// ---------------------------------------------------------------------------

func newHandlerRequest(t *testing.T, body string) *http.Request {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/authz/check", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	return req
}

// ---------------------------------------------------------------------------
// TestAuthzHandler_Check
// ---------------------------------------------------------------------------

func TestAuthzHandler_Check(t *testing.T) {
	// Sentinel values reused by table rows that do need the checker.
	allowedResp := &authz.CheckResponse{Allowed: true}
	deniedResp := &authz.CheckResponse{Allowed: false}
	internalErr := fmt.Errorf("internal")

	tests := []struct {
		name string

		// body is the raw JSON sent as the request body.
		body string

		// setupChecker, when non-nil, is called with the mockChecker so the
		// test can register expected calls.  When nil the checker is never
		// expected to be called.
		setupChecker func(mc *mockChecker)

		// setupLogger, when non-nil, is called to register logger expectations.
		setupLogger func(ml *loggermock.MockLogger)

		wantStatus  int
		wantAllowed bool   // only inspected when wantStatus == 200
		wantErrFrag string // substring expected in the error field
	}{
		// -----------------------------------------------------------------
		// Happy-path cases
		// -----------------------------------------------------------------
		{
			name: "valid allowed request",
			body: `{"tenant_id":1,"user_id":1,"resource_type":"doc","resource_id":"456","access_level":"read"}`,
			setupChecker: func(mc *mockChecker) {
				mc.On("Check", mock.Anything, &authz.CheckRequest{
					TenantID:     1,
					UserID:       1,
					ResourceType: "doc",
					ResourceID:   "456",
					AccessLevel:  "read",
				}).Return(allowedResp, nil)
			},
			wantStatus:  http.StatusOK,
			wantAllowed: true,
		},
		{
			name: "valid denied request",
			body: `{"tenant_id":1,"user_id":1,"resource_type":"doc","resource_id":"456","access_level":"read"}`,
			setupChecker: func(mc *mockChecker) {
				mc.On("Check", mock.Anything, &authz.CheckRequest{
					TenantID:     1,
					UserID:       1,
					ResourceType: "doc",
					ResourceID:   "456",
					AccessLevel:  "read",
				}).Return(deniedResp, nil)
			},
			wantStatus:  http.StatusOK,
			wantAllowed: false,
		},
		// -----------------------------------------------------------------
		// Request-decoding / validation failures  → 400
		// -----------------------------------------------------------------
		{
			name:        "invalid JSON body",
			body:        `{not valid json`,
			wantStatus:  http.StatusBadRequest,
			wantErrFrag: "invalid request body",
		},
		{
			name:        "missing required field tenant_id (zero value)",
			body:        `{"tenant_id":0,"user_id":1,"resource_type":"doc","resource_id":"456","access_level":"read"}`,
			wantStatus:  http.StatusBadRequest,
			wantErrFrag: "TenantID",
		},
		{
			name:        "missing user_id",
			body:        `{"tenant_id":1,"resource_type":"doc","resource_id":"456","access_level":"read"}`,
			wantStatus:  http.StatusBadRequest,
			wantErrFrag: "UserID",
		},
		{
			name:        "missing resource_type",
			body:        `{"tenant_id":1,"user_id":1,"resource_id":"456","access_level":"read"}`,
			wantStatus:  http.StatusBadRequest,
			wantErrFrag: "ResourceType",
		},
		{
			name:        "invalid access_level not in admin/write/read",
			body:        `{"tenant_id":1,"user_id":1,"resource_type":"doc","resource_id":"456","access_level":"superadmin"}`,
			wantStatus:  http.StatusBadRequest,
			wantErrFrag: "AccessLevel",
		},
		// -----------------------------------------------------------------
		// Checker returns error  → 500
		// -----------------------------------------------------------------
		{
			name: "checker returns error",
			body: `{"tenant_id":1,"user_id":1,"resource_type":"doc","resource_id":"456","access_level":"read"}`,
			setupChecker: func(mc *mockChecker) {
				mc.On("Check", mock.Anything, mock.AnythingOfType("*authz.CheckRequest")).
					Return(nil, internalErr)
			},
			setupLogger: func(ml *loggermock.MockLogger) {
				ml.EXPECT().Error("authz check failed", "error", internalErr).Once()
			},
			wantStatus:  http.StatusInternalServerError,
			wantErrFrag: "internal server error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Build mocks.
			mc := &mockChecker{}
			if tt.setupChecker != nil {
				tt.setupChecker(mc)
			}

			ml := loggermock.NewMockLogger(t)
			if tt.setupLogger != nil {
				tt.setupLogger(ml)
			}

			// Build handler.
			h := authz.NewHandler(mc, ml)

			// Execute request.
			req := newHandlerRequest(t, tt.body)
			rec := httptest.NewRecorder()
			h.Check(rec, req)

			// Assert status code.
			assert.Equal(t, tt.wantStatus, rec.Code)

			// Decode response body.
			var resp handlerCheckResponse
			require.NoError(t, json.NewDecoder(rec.Body).Decode(&resp))

			if tt.wantStatus == http.StatusOK {
				assert.Equal(t, tt.wantAllowed, resp.Allowed)
			} else {
				assert.Contains(t, resp.Error, tt.wantErrFrag)
			}

			// Verify all mock expectations met.
			mc.AssertExpectations(t)
			// loggermock expectations are asserted automatically via t.Cleanup
			// registered by loggermock.NewMockLogger.
		})
	}
}

// ---------------------------------------------------------------------------
// TestAuthzHandler_Check_AllAccessLevels
// ---------------------------------------------------------------------------

// TestAuthzHandler_Check_AllAccessLevels checks that each valid access level
// value (admin, write, read) passes validation and reaches the checker.
func TestAuthzHandler_Check_AllAccessLevels(t *testing.T) {
	for _, level := range []string{"admin", "write", "read"} {
		level := level
		t.Run(level, func(t *testing.T) {
			mc := &mockChecker{}
			mc.On("Check", mock.Anything, mock.MatchedBy(func(r *authz.CheckRequest) bool {
				return r.AccessLevel == level
			})).Return(&authz.CheckResponse{Allowed: true}, nil)

			ml := loggermock.NewMockLogger(t)
			h := authz.NewHandler(mc, ml)

			body := fmt.Sprintf(
				`{"tenant_id":1,"user_id":1,"resource_type":"doc","resource_id":"1","access_level":%q}`,
				level,
			)
			req := newHandlerRequest(t, body)
			rec := httptest.NewRecorder()
			h.Check(rec, req)

			assert.Equal(t, http.StatusOK, rec.Code)
			mc.AssertExpectations(t)
		})
	}
}

// ---------------------------------------------------------------------------
// TestAuthzHandler_Check_ContentType
// ---------------------------------------------------------------------------

// TestAuthzHandler_Check_ContentType verifies that the handler always responds
// with application/json regardless of the outcome.
func TestAuthzHandler_Check_ContentType(t *testing.T) {
	tests := []struct {
		name string
		body string
		// wantStatus is the expected HTTP status code
		wantStatus int
		// setupChecker is optional; nil means checker is not expected to be called
		setupChecker func(mc *mockChecker)
		// setupLogger is optional
		setupLogger func(ml *loggermock.MockLogger)
	}{
		{
			name: "200 response has application/json",
			body: `{"tenant_id":1,"user_id":2,"resource_type":"file","resource_id":"1","access_level":"write"}`,
			setupChecker: func(mc *mockChecker) {
				mc.On("Check", mock.Anything, mock.AnythingOfType("*authz.CheckRequest")).
					Return(&authz.CheckResponse{Allowed: false}, nil)
			},
			wantStatus: http.StatusOK,
		},
		{
			name:       "400 response has application/json",
			body:       `{}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "500 response has application/json",
			body: `{"tenant_id":1,"user_id":2,"resource_type":"file","resource_id":"1","access_level":"write"}`,
			setupChecker: func(mc *mockChecker) {
				mc.On("Check", mock.Anything, mock.AnythingOfType("*authz.CheckRequest")).
					Return(nil, fmt.Errorf("boom"))
			},
			setupLogger: func(ml *loggermock.MockLogger) {
				ml.EXPECT().Error("authz check failed", "error", mock.Anything).Once()
			},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mc := &mockChecker{}
			if tt.setupChecker != nil {
				tt.setupChecker(mc)
			}
			ml := loggermock.NewMockLogger(t)
			if tt.setupLogger != nil {
				tt.setupLogger(ml)
			}

			h := authz.NewHandler(mc, ml)
			req := newHandlerRequest(t, tt.body)
			rec := httptest.NewRecorder()
			h.Check(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)
			assert.Contains(t, rec.Header().Get("Content-Type"), "application/json")
			mc.AssertExpectations(t)
		})
	}
}

// ---------------------------------------------------------------------------
// TestAuthzHandler_Check_WildcardResourceID
// ---------------------------------------------------------------------------

// TestAuthzHandler_Check_WildcardResourceID verifies that a "*" resource_id
// in the request body is accepted by validation (it is a non-empty string) and
// forwarded to the checker unchanged.
func TestAuthzHandler_Check_WildcardResourceID(t *testing.T) {
	mc := &mockChecker{}
	mc.On("Check", mock.Anything, &authz.CheckRequest{
		TenantID:     5,
		UserID:       3,
		ResourceType: "report",
		ResourceID:   "*",
		AccessLevel:  "admin",
	}).Return(&authz.CheckResponse{Allowed: true}, nil)

	ml := loggermock.NewMockLogger(t)
	h := authz.NewHandler(mc, ml)

	req := newHandlerRequest(t,
		`{"tenant_id":5,"user_id":3,"resource_type":"report","resource_id":"*","access_level":"admin"}`,
	)
	rec := httptest.NewRecorder()
	h.Check(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var resp handlerCheckResponse
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&resp))
	assert.True(t, resp.Allowed)
	mc.AssertExpectations(t)
}

// ---------------------------------------------------------------------------
// TestAuthzHandler_Check_MissingResourceID
// ---------------------------------------------------------------------------

// TestAuthzHandler_Check_MissingResourceID confirms that omitting resource_id
// entirely (empty string after decode) fails the required validation tag and
// returns 400.
func TestAuthzHandler_Check_MissingResourceID(t *testing.T) {
	mc := &mockChecker{}
	ml := loggermock.NewMockLogger(t)
	h := authz.NewHandler(mc, ml)

	req := newHandlerRequest(t,
		`{"tenant_id":1,"user_id":1,"resource_type":"doc","access_level":"read"}`,
	)
	rec := httptest.NewRecorder()
	h.Check(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)

	var resp handlerCheckResponse
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&resp))
	assert.Contains(t, resp.Error, "ResourceID")
	mc.AssertExpectations(t)
}

// ---------------------------------------------------------------------------
// TestAuthzHandler_NewHandler
// ---------------------------------------------------------------------------

// TestAuthzHandler_NewHandler is a sanity check that NewHandler returns a
// non-nil *Handler with the checker and logger correctly assigned.
func TestAuthzHandler_NewHandler(t *testing.T) {
	mc := &mockChecker{}
	ml := loggermock.NewMockLogger(t)

	h := authz.NewHandler(mc, ml)

	require.NotNil(t, h)
	assert.Equal(t, mc, h.Checker)
	assert.Equal(t, ml, h.Log)
}

// ---------------------------------------------------------------------------
// TestAuthzHandler_Check_EmptyBody
// ---------------------------------------------------------------------------

// TestAuthzHandler_Check_EmptyBody verifies that an entirely empty request body
// causes a 400 decode error before validation is even attempted.
func TestAuthzHandler_Check_EmptyBody(t *testing.T) {
	mc := &mockChecker{}
	ml := loggermock.NewMockLogger(t)
	h := authz.NewHandler(mc, ml)

	req := newHandlerRequest(t, "")
	rec := httptest.NewRecorder()
	h.Check(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)

	var resp handlerCheckResponse
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&resp))
	assert.Contains(t, resp.Error, "invalid request body")
	mc.AssertExpectations(t)
}

// ---------------------------------------------------------------------------
// TestAuthzHandler_Check_CheckerNotCalledOnValidationError
// ---------------------------------------------------------------------------

// TestAuthzHandler_Check_CheckerNotCalledOnValidationError verifies that the
// checker is never invoked when the request body fails validation.  The
// mockChecker has no expectations registered; if Check were called,
// AssertExpectations would report a failure.
func TestAuthzHandler_Check_CheckerNotCalledOnValidationError(t *testing.T) {
	mc := &mockChecker{} // no expectations – any call would cause a test failure
	ml := loggermock.NewMockLogger(t)
	h := authz.NewHandler(mc, ml)

	// tenant_id is 0, which fails the "required" validation tag.
	req := newHandlerRequest(t,
		`{"tenant_id":0,"user_id":1,"resource_type":"doc","resource_id":"1","access_level":"read"}`,
	)
	rec := httptest.NewRecorder()
	h.Check(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	mc.AssertExpectations(t)
}

// ---------------------------------------------------------------------------
// TestAuthzHandler_Check_LoggerCalledOnCheckerError
// ---------------------------------------------------------------------------

// TestAuthzHandler_Check_LoggerCalledOnCheckerError verifies that when the
// checker returns an error the handler logs it with the correct message and key
// before returning 500.
func TestAuthzHandler_Check_LoggerCalledOnCheckerError(t *testing.T) {
	checkerErr := errors.New("downstream failure")

	mc := &mockChecker{}
	mc.On("Check", mock.Anything, mock.AnythingOfType("*authz.CheckRequest")).
		Return(nil, checkerErr)

	ml := loggermock.NewMockLogger(t)
	ml.EXPECT().Error("authz check failed", "error", checkerErr).Once()

	h := authz.NewHandler(mc, ml)

	req := newHandlerRequest(t,
		`{"tenant_id":1,"user_id":1,"resource_type":"doc","resource_id":"456","access_level":"write"}`,
	)
	rec := httptest.NewRecorder()
	h.Check(rec, req)

	assert.Equal(t, http.StatusInternalServerError, rec.Code)

	var resp handlerCheckResponse
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&resp))
	assert.Equal(t, "internal server error", resp.Error)

	mc.AssertExpectations(t)
}
