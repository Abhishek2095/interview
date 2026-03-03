package authz_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Abhishek2095/interview/internal/app"
	"github.com/Abhishek2095/interview/internal/authz"
	"github.com/Abhishek2095/interview/internal/permission"
	"github.com/Abhishek2095/interview/internal/role"
	"github.com/Abhishek2095/interview/internal/rolemap"
	"github.com/Abhishek2095/interview/internal/user"
	"github.com/Abhishek2095/interview/pkg/cache/cachemock"
	"github.com/Abhishek2095/interview/pkg/logger/loggermock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// mockChecker – inline testify-based mock for authz.Checker
// ---------------------------------------------------------------------------

type mockChecker struct{ mock.Mock }

func (m *mockChecker) Check(ctx context.Context, req *authz.CheckRequest) (*authz.CheckResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*authz.CheckResponse), args.Error(1)
}

// ---------------------------------------------------------------------------
// Inline stub implementations of the private app-layer interfaces.
// These satisfy the same method signatures consumed by app.CanAccessService.
// ---------------------------------------------------------------------------

type stubUserReader struct {
	fn func(ctx context.Context, id uint) (*user.User, error)
}

func (s *stubUserReader) GetByID(ctx context.Context, id uint) (*user.User, error) {
	return s.fn(ctx, id)
}

type stubRoleAssignmentReader struct {
	fn func(ctx context.Context, userID uint) ([]rolemap.RoleMap, error)
}

func (s *stubRoleAssignmentReader) GetByUserID(ctx context.Context, userID uint) ([]rolemap.RoleMap, error) {
	return s.fn(ctx, userID)
}

type stubRoleAccessReader struct {
	fn func(ctx context.Context, roleID uint) ([]role.RoleAccess, error)
}

func (s *stubRoleAccessReader) GetAccess(ctx context.Context, roleID uint) ([]role.RoleAccess, error) {
	return s.fn(ctx, roleID)
}

type stubPermBatchReader struct {
	fn func(ctx context.Context, ids []uint, resourceType, resourceID string, accessLevels []permission.AccessLevel) ([]permission.Permission, error)
}

func (s *stubPermBatchReader) GetMatchingByIDsAndResource(ctx context.Context, ids []uint, resourceType, resourceID string, accessLevels []permission.AccessLevel) ([]permission.Permission, error) {
	return s.fn(ctx, ids, resourceType, resourceID, accessLevels)
}

// ---------------------------------------------------------------------------
// TestNewChecker – verifies the constructor returns a non-nil Checker
// ---------------------------------------------------------------------------

func TestNewChecker_ReturnsNonNil(t *testing.T) {
	mockLog := loggermock.NewMockLogger(t)
	mockCache := cachemock.NewMockCache(t)

	svc := app.NewCanAccessService(
		&stubUserReader{fn: func(_ context.Context, _ uint) (*user.User, error) { return nil, nil }},
		&stubRoleAssignmentReader{fn: func(_ context.Context, _ uint) ([]rolemap.RoleMap, error) { return nil, nil }},
		&stubRoleAccessReader{fn: func(_ context.Context, _ uint) ([]role.RoleAccess, error) { return nil, nil }},
		&stubPermBatchReader{fn: func(_ context.Context, _ []uint, _, _ string, _ []permission.AccessLevel) ([]permission.Permission, error) {
			return nil, nil
		}},
		mockCache,
		mockLog,
	)

	c := authz.NewChecker(svc)
	require.NotNil(t, c)
}

// ---------------------------------------------------------------------------
// Helpers for building a real CanAccessService wired with stubs
// ---------------------------------------------------------------------------

// buildCanAccessService assembles a *app.CanAccessService from the four
// stub implementations supplied by the caller and a no-op logger / cache.
func buildCanAccessService(
	t *testing.T,
	users *stubUserReader,
	assignments *stubRoleAssignmentReader,
	roleAccess *stubRoleAccessReader,
	perms *stubPermBatchReader,
) *app.CanAccessService {
	t.Helper()
	mockLog := loggermock.NewMockLogger(t)
	mockCache := cachemock.NewMockCache(t)
	// The cache will always miss so that the stub data drives every lookup.
	mockCache.EXPECT().Get(mock.Anything, mock.Anything).
		Return("", errors.New("cache miss")).
		Maybe()
	mockCache.EXPECT().Set(mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(nil).
		Maybe()
	return app.NewCanAccessService(users, assignments, roleAccess, perms, mockCache, mockLog)
}

// ---------------------------------------------------------------------------
// TestChecker_Check_Allowed
// ---------------------------------------------------------------------------

// TestChecker_Check_Allowed creates a real checker backed by a real
// CanAccessService and verifies that Allowed=true is returned when the user
// has a role with a permission that exactly matches the request.
func TestChecker_Check_Allowed(t *testing.T) {
	const (
		tenantID uint = 1
		userID   uint = 1
		roleID   uint = 10
		permID   uint = 100
	)

	svc := buildCanAccessService(t,
		&stubUserReader{
			fn: func(_ context.Context, id uint) (*user.User, error) {
				require.Equal(t, userID, id)
				return &user.User{Name: "Alice", TenantID: tenantID}, nil
			},
		},
		&stubRoleAssignmentReader{
			fn: func(_ context.Context, uid uint) ([]rolemap.RoleMap, error) {
				require.Equal(t, userID, uid)
				return []rolemap.RoleMap{{UserID: userID, RoleID: roleID}}, nil
			},
		},
		&stubRoleAccessReader{
			fn: func(_ context.Context, rid uint) ([]role.RoleAccess, error) {
				require.Equal(t, roleID, rid)
				return []role.RoleAccess{
					{RoleID: roleID, AccessID: permID, AccessType: role.AccessTypePermission},
				}, nil
			},
		},
		&stubPermBatchReader{
			fn: func(_ context.Context, ids []uint, resourceType, resourceID string, _ []permission.AccessLevel) ([]permission.Permission, error) {
				require.Equal(t, []uint{permID}, ids)
				require.Equal(t, "doc", resourceType)
				require.Equal(t, "456", resourceID)
				return []permission.Permission{
					{
						Name:         "doc-read",
						TenantID:     tenantID,
						ResourceType: "doc",
						ResourceID:   "456",
						AccessLevel:  permission.AccessLevelRead,
					},
				}, nil
			},
		},
	)

	checker := authz.NewChecker(svc)
	resp, err := checker.Check(context.Background(), &authz.CheckRequest{
		TenantID:     tenantID,
		UserID:       userID,
		ResourceType: "doc",
		ResourceID:   "456",
		AccessLevel:  "read",
	})

	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.True(t, resp.Allowed)
}

// ---------------------------------------------------------------------------
// TestChecker_Check_Denied
// ---------------------------------------------------------------------------

// TestChecker_Check_Denied verifies that Allowed=false is returned when the
// user's permission covers a different resource ID than the one requested.
func TestChecker_Check_Denied(t *testing.T) {
	const (
		tenantID uint = 1
		userID   uint = 1
		roleID   uint = 10
		permID   uint = 100
	)

	svc := buildCanAccessService(t,
		&stubUserReader{
			fn: func(_ context.Context, _ uint) (*user.User, error) {
				return &user.User{Name: "Bob", TenantID: tenantID}, nil
			},
		},
		&stubRoleAssignmentReader{
			fn: func(_ context.Context, _ uint) ([]rolemap.RoleMap, error) {
				return []rolemap.RoleMap{{UserID: userID, RoleID: roleID}}, nil
			},
		},
		&stubRoleAccessReader{
			fn: func(_ context.Context, _ uint) ([]role.RoleAccess, error) {
				return []role.RoleAccess{
					{RoleID: roleID, AccessID: permID, AccessType: role.AccessTypePermission},
				}, nil
			},
		},
		&stubPermBatchReader{
			fn: func(_ context.Context, _ []uint, _, _ string, _ []permission.AccessLevel) ([]permission.Permission, error) {
				// DB filters out the permission (wrong resource_id); return empty.
				return []permission.Permission{}, nil
			},
		},
	)

	checker := authz.NewChecker(svc)
	resp, err := checker.Check(context.Background(), &authz.CheckRequest{
		TenantID:     tenantID,
		UserID:       userID,
		ResourceType: "doc",
		ResourceID:   "456",
		AccessLevel:  "read",
	})

	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.False(t, resp.Allowed)
}

// ---------------------------------------------------------------------------
// TestChecker_Check_Error
// ---------------------------------------------------------------------------

// TestChecker_Check_Error verifies that an error returned by the users reader
// (user not found) is propagated back to the caller unchanged.
func TestChecker_Check_Error(t *testing.T) {
	lookupErr := errors.New("user not found")

	svc := buildCanAccessService(t,
		&stubUserReader{
			fn: func(_ context.Context, _ uint) (*user.User, error) {
				return nil, lookupErr
			},
		},
		// The remaining stubs must never be reached.
		&stubRoleAssignmentReader{
			fn: func(_ context.Context, _ uint) ([]rolemap.RoleMap, error) {
				t.Fatal("unexpected call to assignments reader")
				return nil, nil
			},
		},
		&stubRoleAccessReader{
			fn: func(_ context.Context, _ uint) ([]role.RoleAccess, error) {
				t.Fatal("unexpected call to role access reader")
				return nil, nil
			},
		},
		&stubPermBatchReader{
			fn: func(_ context.Context, _ []uint, _, _ string, _ []permission.AccessLevel) ([]permission.Permission, error) {
				t.Fatal("unexpected call to permission reader")
				return nil, nil
			},
		},
	)

	checker := authz.NewChecker(svc)
	resp, err := checker.Check(context.Background(), &authz.CheckRequest{
		TenantID:     1,
		UserID:       99,
		ResourceType: "doc",
		ResourceID:   "456",
		AccessLevel:  "read",
	})

	require.Error(t, err)
	assert.ErrorIs(t, err, lookupErr)
	assert.Nil(t, resp)
}

// ---------------------------------------------------------------------------
// TestChecker_Check_InvalidAccessLevel
// ---------------------------------------------------------------------------

// TestChecker_Check_InvalidAccessLevel passes an AccessLevel string that is
// not admin/write/read. CanAccess now validates the request upfront using
// go-playground/validator (oneof=admin write read), so an unrecognised level
// returns a validation error before any I/O is attempted.
func TestChecker_Check_InvalidAccessLevel(t *testing.T) {
	svc := buildCanAccessService(t,
		&stubUserReader{
			fn: func(_ context.Context, _ uint) (*user.User, error) {
				t.Fatal("unexpected call: user reader should not be reached after validation failure")
				return nil, nil
			},
		},
		&stubRoleAssignmentReader{
			fn: func(_ context.Context, _ uint) ([]rolemap.RoleMap, error) {
				t.Fatal("unexpected call: assignment reader should not be reached")
				return nil, nil
			},
		},
		&stubRoleAccessReader{
			fn: func(_ context.Context, _ uint) ([]role.RoleAccess, error) {
				t.Fatal("unexpected call: role access reader should not be reached")
				return nil, nil
			},
		},
		&stubPermBatchReader{
			fn: func(_ context.Context, _ []uint, _, _ string, _ []permission.AccessLevel) ([]permission.Permission, error) {
				t.Fatal("unexpected call: permission reader should not be reached")
				return nil, nil
			},
		},
	)

	checker := authz.NewChecker(svc)
	resp, err := checker.Check(context.Background(), &authz.CheckRequest{
		TenantID:     1,
		UserID:       1,
		ResourceType: "doc",
		ResourceID:   "456",
		AccessLevel:  "superadmin",
	})

	require.Error(t, err, "expected validation error for unrecognised access level")
	assert.Nil(t, resp)
}

// ---------------------------------------------------------------------------
// TestChecker_Check_mockChecker – delegation tests using the inline mock
// ---------------------------------------------------------------------------

// TestChecker_Check_mockChecker exercises the Checker interface contract
// directly through the inline mockChecker, confirming that callers can rely
// on standard argument-matching behaviour.
func TestChecker_Check_mockChecker(t *testing.T) {
	ctx := context.Background()
	req := &authz.CheckRequest{
		TenantID:     1,
		UserID:       1,
		ResourceType: "doc",
		ResourceID:   "456",
		AccessLevel:  "read",
	}

	t.Run("mock returns allowed true", func(t *testing.T) {
		mc := &mockChecker{}
		mc.On("Check", ctx, req).Return(&authz.CheckResponse{Allowed: true}, nil)

		resp, err := mc.Check(ctx, req)

		require.NoError(t, err)
		assert.True(t, resp.Allowed)
		mc.AssertExpectations(t)
	})

	t.Run("mock returns allowed false", func(t *testing.T) {
		mc := &mockChecker{}
		mc.On("Check", ctx, req).Return(&authz.CheckResponse{Allowed: false}, nil)

		resp, err := mc.Check(ctx, req)

		require.NoError(t, err)
		assert.False(t, resp.Allowed)
		mc.AssertExpectations(t)
	})

	t.Run("mock returns error", func(t *testing.T) {
		wantErr := errors.New("internal failure")
		mc := &mockChecker{}
		mc.On("Check", ctx, req).Return(nil, wantErr)

		resp, err := mc.Check(ctx, req)

		require.Error(t, err)
		assert.ErrorIs(t, err, wantErr)
		assert.Nil(t, resp)
		mc.AssertExpectations(t)
	})
}
