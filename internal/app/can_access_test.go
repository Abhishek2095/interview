package app_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/Abhishek2095/interview/internal/app"
	"github.com/Abhishek2095/interview/internal/permission"
	"github.com/Abhishek2095/interview/internal/role"
	"github.com/Abhishek2095/interview/internal/rolemap"
	"github.com/Abhishek2095/interview/internal/user"
	"github.com/Abhishek2095/interview/pkg/cache"
	"github.com/Abhishek2095/interview/pkg/cache/cachemock"
	"github.com/Abhishek2095/interview/pkg/logger/loggermock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// Inline mock implementations for the four unexported interfaces in app.
// ---------------------------------------------------------------------------

type mockUserReader struct{ mock.Mock }

func (m *mockUserReader) GetByID(ctx context.Context, id uint) (*user.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*user.User), args.Error(1)
}

type mockRoleAssignmentReader struct{ mock.Mock }

func (m *mockRoleAssignmentReader) GetByUserID(ctx context.Context, userID uint) ([]rolemap.RoleMap, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).([]rolemap.RoleMap), args.Error(1)
}

type mockRoleAccessReader struct{ mock.Mock }

func (m *mockRoleAccessReader) GetAccess(ctx context.Context, roleID uint) ([]role.RoleAccess, error) {
	args := m.Called(ctx, roleID)
	return args.Get(0).([]role.RoleAccess), args.Error(1)
}

type mockPermBatchReader struct{ mock.Mock }

func (m *mockPermBatchReader) GetMatchingByIDsAndResource(
	ctx context.Context,
	ids []uint,
	resourceType string,
	resourceID string,
	accessLevels []permission.AccessLevel,
) ([]permission.Permission, error) {
	args := m.Called(ctx, ids, resourceType, resourceID, accessLevels)
	return args.Get(0).([]permission.Permission), args.Error(1)
}

// ---------------------------------------------------------------------------
// Helper to construct a CanAccessService wiring all collaborators.
// ---------------------------------------------------------------------------

func newSvc(
	t *testing.T,
	users *mockUserReader,
	assign *mockRoleAssignmentReader,
	ra *mockRoleAccessReader,
	perms *mockPermBatchReader,
	c *cachemock.MockCache,
) *app.CanAccessService {
	t.Helper()
	return app.NewCanAccessService(users, assign, ra, perms, c, loggermock.NewMockLogger(t))
}

// ---------------------------------------------------------------------------
// Shared fixture helpers.
// ---------------------------------------------------------------------------

func userWithTenant(id, tenantID uint) *user.User {
	u := &user.User{TenantID: tenantID}
	u.ID = id
	return u
}

func roleMapEntry(userID, roleID uint) rolemap.RoleMap {
	rm := rolemap.RoleMap{UserID: userID, RoleID: roleID}
	return rm
}

func permAccess(roleID, permID uint) role.RoleAccess {
	ra := role.RoleAccess{
		RoleID:     roleID,
		AccessID:   permID,
		AccessType: role.AccessTypePermission,
	}
	return ra
}

func roleAccess(roleID, inheritedRoleID uint) role.RoleAccess {
	ra := role.RoleAccess{
		RoleID:     roleID,
		AccessID:   inheritedRoleID,
		AccessType: role.AccessTypeRole,
	}
	return ra
}

func makePermission(id uint, resType, resID string, level permission.AccessLevel) permission.Permission {
	p := permission.Permission{
		ResourceType: resType,
		ResourceID:   resID,
		AccessLevel:  level,
	}
	p.ID = id
	return p
}

func cacheKeyFor(roleID uint) string {
	return fmt.Sprintf("authz:role:%d:perms", roleID)
}

// ---------------------------------------------------------------------------
// Test 1 — user not found: GetByID returns an error.
// ---------------------------------------------------------------------------

func TestCanAccess_UserNotFound(t *testing.T) {
	users := &mockUserReader{}
	assign := &mockRoleAssignmentReader{}
	ra := &mockRoleAccessReader{}
	perms := &mockPermBatchReader{}
	c := cachemock.NewMockCache(t)

	svc := newSvc(t, users, assign, ra, perms, c)
	ctx := context.Background()

	lookupErr := errors.New("user not found")
	users.On("GetByID", ctx, uint(99)).Return(nil, lookupErr)

	resp, err := svc.CanAccess(ctx, &app.CanAccessRequest{
		TenantID:     1,
		UserID:       99,
		ResourceType: "doc",
		ResourceID:   "1",
		AccessLevel:  permission.AccessLevelRead,
	})

	require.ErrorIs(t, err, lookupErr)
	assert.Nil(t, resp)
	users.AssertExpectations(t)
}

// ---------------------------------------------------------------------------
// Test 2 — user exists but belongs to a different tenant.
// ---------------------------------------------------------------------------

func TestCanAccess_UserWrongTenant(t *testing.T) {
	users := &mockUserReader{}
	assign := &mockRoleAssignmentReader{}
	ra := &mockRoleAccessReader{}
	perms := &mockPermBatchReader{}
	c := cachemock.NewMockCache(t)

	svc := newSvc(t, users, assign, ra, perms, c)
	ctx := context.Background()

	users.On("GetByID", ctx, uint(1)).Return(userWithTenant(1, 1), nil)

	resp, err := svc.CanAccess(ctx, &app.CanAccessRequest{
		TenantID:     2, // mismatch
		UserID:       1,
		ResourceType: "doc",
		ResourceID:   "1",
		AccessLevel:  permission.AccessLevelRead,
	})

	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.False(t, resp.Allowed)
	users.AssertExpectations(t)
}

// ---------------------------------------------------------------------------
// Test 3 — user has no role assignments.
// ---------------------------------------------------------------------------

func TestCanAccess_UserHasNoRoles(t *testing.T) {
	users := &mockUserReader{}
	assign := &mockRoleAssignmentReader{}
	ra := &mockRoleAccessReader{}
	perms := &mockPermBatchReader{}
	c := cachemock.NewMockCache(t)

	svc := newSvc(t, users, assign, ra, perms, c)
	ctx := context.Background()

	users.On("GetByID", ctx, uint(1)).Return(userWithTenant(1, 10), nil)
	assign.On("GetByUserID", ctx, uint(1)).Return([]rolemap.RoleMap{}, nil)

	resp, err := svc.CanAccess(ctx, &app.CanAccessRequest{
		TenantID:     10,
		UserID:       1,
		ResourceType: "doc",
		ResourceID:   "1",
		AccessLevel:  permission.AccessLevelRead,
	})

	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.False(t, resp.Allowed)
	users.AssertExpectations(t)
	assign.AssertExpectations(t)
}

// ---------------------------------------------------------------------------
// Test 4 — GetByUserID returns an error.
// ---------------------------------------------------------------------------

func TestCanAccess_RoleAssignmentError(t *testing.T) {
	users := &mockUserReader{}
	assign := &mockRoleAssignmentReader{}
	ra := &mockRoleAccessReader{}
	perms := &mockPermBatchReader{}
	c := cachemock.NewMockCache(t)

	svc := newSvc(t, users, assign, ra, perms, c)
	ctx := context.Background()

	assignErr := errors.New("db error")
	users.On("GetByID", ctx, uint(1)).Return(userWithTenant(1, 10), nil)
	assign.On("GetByUserID", ctx, uint(1)).Return([]rolemap.RoleMap{}, assignErr)

	resp, err := svc.CanAccess(ctx, &app.CanAccessRequest{
		TenantID:     10,
		UserID:       1,
		ResourceType: "doc",
		ResourceID:   "1",
		AccessLevel:  permission.AccessLevelRead,
	})

	require.ErrorIs(t, err, assignErr)
	assert.Nil(t, resp)
	users.AssertExpectations(t)
	assign.AssertExpectations(t)
}

// ---------------------------------------------------------------------------
// Test 5 — permission exists but for a different resource type.
// ---------------------------------------------------------------------------

func TestCanAccess_NoMatchingPermission(t *testing.T) {
	users := &mockUserReader{}
	assign := &mockRoleAssignmentReader{}
	ra := &mockRoleAccessReader{}
	perms := &mockPermBatchReader{}
	c := cachemock.NewMockCache(t)

	svc := newSvc(t, users, assign, ra, perms, c)
	ctx := context.Background()

	const (
		userID uint = 1
		roleID uint = 10
		permID uint = 100
	)

	users.On("GetByID", ctx, userID).Return(userWithTenant(userID, 5), nil)
	assign.On("GetByUserID", ctx, userID).Return([]rolemap.RoleMap{roleMapEntry(userID, roleID)}, nil)

	c.On("Get", ctx, cacheKeyFor(roleID)).Return("", cache.ErrNotFound)
	ra.On("GetAccess", ctx, roleID).Return([]role.RoleAccess{permAccess(roleID, permID)}, nil)
	c.On("Set", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil).Maybe()

	// DB returns no rows: permission is for "doc/*" but request asks for "invoice/1".
	perms.On("GetMatchingByIDsAndResource", ctx, []uint{permID}, "invoice", "1",
		mock.MatchedBy(func(levels []permission.AccessLevel) bool { return len(levels) > 0 }),
	).Return([]permission.Permission{}, nil)

	resp, err := svc.CanAccess(ctx, &app.CanAccessRequest{
		TenantID:     5,
		UserID:       userID,
		ResourceType: "invoice",
		ResourceID:   "1",
		AccessLevel:  permission.AccessLevelRead,
	})

	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.False(t, resp.Allowed)
}

// ---------------------------------------------------------------------------
// Test 6 — exact resource ID match grants access.
// ---------------------------------------------------------------------------

func TestCanAccess_ExactResourceMatch(t *testing.T) {
	users := &mockUserReader{}
	assign := &mockRoleAssignmentReader{}
	ra := &mockRoleAccessReader{}
	perms := &mockPermBatchReader{}
	c := cachemock.NewMockCache(t)

	svc := newSvc(t, users, assign, ra, perms, c)
	ctx := context.Background()

	const (
		userID uint = 1
		roleID uint = 10
		permID uint = 100
	)

	users.On("GetByID", ctx, userID).Return(userWithTenant(userID, 5), nil)
	assign.On("GetByUserID", ctx, userID).Return([]rolemap.RoleMap{roleMapEntry(userID, roleID)}, nil)

	c.On("Get", ctx, cacheKeyFor(roleID)).Return("", cache.ErrNotFound)
	ra.On("GetAccess", ctx, roleID).Return([]role.RoleAccess{permAccess(roleID, permID)}, nil)
	c.On("Set", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil).Maybe()

	perms.On("GetMatchingByIDsAndResource", ctx, []uint{permID}, "doc", "456",
		mock.MatchedBy(func(levels []permission.AccessLevel) bool { return len(levels) > 0 }),
	).Return([]permission.Permission{makePermission(permID, "doc", "456", permission.AccessLevelRead)}, nil)

	resp, err := svc.CanAccess(ctx, &app.CanAccessRequest{
		TenantID:     5,
		UserID:       userID,
		ResourceType: "doc",
		ResourceID:   "456",
		AccessLevel:  permission.AccessLevelRead,
	})

	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.True(t, resp.Allowed)
}

// ---------------------------------------------------------------------------
// Test 7 — wildcard resource ID matches any resource ID.
// ---------------------------------------------------------------------------

func TestCanAccess_WildcardResourceMatch(t *testing.T) {
	users := &mockUserReader{}
	assign := &mockRoleAssignmentReader{}
	ra := &mockRoleAccessReader{}
	perms := &mockPermBatchReader{}
	c := cachemock.NewMockCache(t)

	svc := newSvc(t, users, assign, ra, perms, c)
	ctx := context.Background()

	const (
		userID uint = 1
		roleID uint = 10
		permID uint = 100
	)

	users.On("GetByID", ctx, userID).Return(userWithTenant(userID, 5), nil)
	assign.On("GetByUserID", ctx, userID).Return([]rolemap.RoleMap{roleMapEntry(userID, roleID)}, nil)

	c.On("Get", ctx, cacheKeyFor(roleID)).Return("", cache.ErrNotFound)
	ra.On("GetAccess", ctx, roleID).Return([]role.RoleAccess{permAccess(roleID, permID)}, nil)
	c.On("Set", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil).Maybe()

	perms.On("GetMatchingByIDsAndResource", ctx, []uint{permID}, "doc", "any-id-whatsoever",
		mock.MatchedBy(func(levels []permission.AccessLevel) bool { return len(levels) > 0 }),
	).Return([]permission.Permission{makePermission(permID, "doc", "*", permission.AccessLevelRead)}, nil)

	resp, err := svc.CanAccess(ctx, &app.CanAccessRequest{
		TenantID:     5,
		UserID:       userID,
		ResourceType: "doc",
		ResourceID:   "any-id-whatsoever",
		AccessLevel:  permission.AccessLevelRead,
	})

	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.True(t, resp.Allowed)
}

// ---------------------------------------------------------------------------
// Test 8 — access-level hierarchy sub-tests.
// ---------------------------------------------------------------------------

func TestCanAccess_AccessLevelHierarchy(t *testing.T) {
	tests := []struct {
		name        string
		granted     permission.AccessLevel
		requested   permission.AccessLevel
		wantAllowed bool
	}{
		{"admin grants read", permission.AccessLevelAdmin, permission.AccessLevelRead, true},
		{"admin grants write", permission.AccessLevelAdmin, permission.AccessLevelWrite, true},
		{"write grants read", permission.AccessLevelWrite, permission.AccessLevelRead, true},
		{"read does not grant write", permission.AccessLevelRead, permission.AccessLevelWrite, false},
		{"read does not grant admin", permission.AccessLevelRead, permission.AccessLevelAdmin, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			users := &mockUserReader{}
			assign := &mockRoleAssignmentReader{}
			ra := &mockRoleAccessReader{}
			perms := &mockPermBatchReader{}
			c := cachemock.NewMockCache(t)

			svc := newSvc(t, users, assign, ra, perms, c)
			ctx := context.Background()

			const (
				userID uint = 1
				roleID uint = 10
				permID uint = 100
			)

			users.On("GetByID", ctx, userID).Return(userWithTenant(userID, 5), nil)
			assign.On("GetByUserID", ctx, userID).Return([]rolemap.RoleMap{roleMapEntry(userID, roleID)}, nil)

			c.On("Get", ctx, cacheKeyFor(roleID)).Return("", cache.ErrNotFound)
			ra.On("GetAccess", ctx, roleID).Return([]role.RoleAccess{permAccess(roleID, permID)}, nil)
			c.On("Set", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil).Maybe()

			// Simulate DB filtering: return the permission only when wantAllowed,
			// empty slice otherwise — mirroring what the SQL WHERE access_level IN (?)
			// clause would produce when granted level is or isn't in the accepted list.
			var returnedPerms []permission.Permission
			if tt.wantAllowed {
				returnedPerms = []permission.Permission{makePermission(permID, "doc", "*", tt.granted)}
			}
			perms.On("GetMatchingByIDsAndResource", ctx, []uint{permID}, "doc", "1",
				mock.MatchedBy(func(levels []permission.AccessLevel) bool { return len(levels) > 0 }),
			).Return(returnedPerms, nil)

			resp, err := svc.CanAccess(ctx, &app.CanAccessRequest{
				TenantID:     5,
				UserID:       userID,
				ResourceType: "doc",
				ResourceID:   "1",
				AccessLevel:  tt.requested,
			})

			require.NoError(t, err)
			require.NotNil(t, resp)
			assert.Equal(t, tt.wantAllowed, resp.Allowed)
		})
	}
}

// ---------------------------------------------------------------------------
// Test 9 — role inheritance: role A → role B → permission P.
// ---------------------------------------------------------------------------

func TestCanAccess_RoleInheritance(t *testing.T) {
	users := &mockUserReader{}
	assign := &mockRoleAssignmentReader{}
	ra := &mockRoleAccessReader{}
	perms := &mockPermBatchReader{}
	c := cachemock.NewMockCache(t)

	svc := newSvc(t, users, assign, ra, perms, c)
	ctx := context.Background()

	const (
		userID  uint = 1
		roleA   uint = 10
		roleB   uint = 20
		permP   uint = 100
	)

	users.On("GetByID", ctx, userID).Return(userWithTenant(userID, 5), nil)
	assign.On("GetByUserID", ctx, userID).Return([]rolemap.RoleMap{roleMapEntry(userID, roleA)}, nil)

	// Both cache lookups miss.
	c.On("Get", ctx, cacheKeyFor(roleA)).Return("", cache.ErrNotFound)
	c.On("Get", ctx, cacheKeyFor(roleB)).Return("", cache.ErrNotFound)

	// Role A inherits from role B.
	ra.On("GetAccess", ctx, roleA).Return([]role.RoleAccess{roleAccess(roleA, roleB)}, nil)
	// Role B directly grants permission P.
	ra.On("GetAccess", ctx, roleB).Return([]role.RoleAccess{permAccess(roleB, permP)}, nil)

	// Both roles cache their resolved permission IDs.
	c.On("Set", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil).Maybe()

	perms.On("GetMatchingByIDsAndResource", ctx, []uint{permP}, "doc", "42",
		mock.MatchedBy(func(levels []permission.AccessLevel) bool { return len(levels) > 0 }),
	).Return([]permission.Permission{makePermission(permP, "doc", "*", permission.AccessLevelRead)}, nil)

	resp, err := svc.CanAccess(ctx, &app.CanAccessRequest{
		TenantID:     5,
		UserID:       userID,
		ResourceType: "doc",
		ResourceID:   "42",
		AccessLevel:  permission.AccessLevelRead,
	})

	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.True(t, resp.Allowed)
}

// ---------------------------------------------------------------------------
// Test 10 — cache hit: second call reuses cached permission IDs.
// ---------------------------------------------------------------------------

func TestCanAccess_CacheHit(t *testing.T) {
	users := &mockUserReader{}
	assign := &mockRoleAssignmentReader{}
	ra := &mockRoleAccessReader{}
	perms := &mockPermBatchReader{}
	c := cachemock.NewMockCache(t)

	svc := newSvc(t, users, assign, ra, perms, c)
	ctx := context.Background()

	const (
		userID uint = 1
		roleID uint = 10
		permID uint = 100
	)

	cacheKey := cacheKeyFor(roleID)
	cachedValue, _ := json.Marshal([]uint{permID})

	// Both calls share the same user/assignment data.
	users.On("GetByID", ctx, userID).Return(userWithTenant(userID, 5), nil).Times(2)
	assign.On("GetByUserID", ctx, userID).Return([]rolemap.RoleMap{roleMapEntry(userID, roleID)}, nil).Times(2)

	// First call: cache miss → GetAccess is called → cache.Set stores the result.
	c.On("Get", ctx, cacheKey).Return("", cache.ErrNotFound).Once()
	ra.On("GetAccess", ctx, roleID).Return([]role.RoleAccess{permAccess(roleID, permID)}, nil).Once()
	c.On("Set", ctx, cacheKey, string(cachedValue), mock.Anything).Return(nil).Once()

	// Second call: cache hit → GetAccess must NOT be called again.
	c.On("Get", ctx, cacheKey).Return(string(cachedValue), nil).Once()

	// GetMatchingByIDsAndResource is called for both requests.
	perms.On("GetMatchingByIDsAndResource", ctx, []uint{permID}, "doc", "1",
		mock.MatchedBy(func(levels []permission.AccessLevel) bool { return len(levels) > 0 }),
	).Return([]permission.Permission{makePermission(permID, "doc", "*", permission.AccessLevelRead)}, nil).Times(2)

	req := &app.CanAccessRequest{
		TenantID:     5,
		UserID:       userID,
		ResourceType: "doc",
		ResourceID:   "1",
		AccessLevel:  permission.AccessLevelRead,
	}

	// First call.
	resp, err := svc.CanAccess(ctx, req)
	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.True(t, resp.Allowed)

	// Second call — GetAccess must not fire because the cache hit returns the IDs.
	resp, err = svc.CanAccess(ctx, req)
	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.True(t, resp.Allowed)

	// Explicit assertion: GetAccess was called exactly once across both invocations.
	ra.AssertNumberOfCalls(t, "GetAccess", 1)
}

// ---------------------------------------------------------------------------
// Test 11 — cyclic role graph: A → B → A; no infinite loop, returns false.
// ---------------------------------------------------------------------------

func TestCanAccess_CyclicRoles(t *testing.T) {
	users := &mockUserReader{}
	assign := &mockRoleAssignmentReader{}
	ra := &mockRoleAccessReader{}
	perms := &mockPermBatchReader{}
	c := cachemock.NewMockCache(t)

	svc := newSvc(t, users, assign, ra, perms, c)
	ctx := context.Background()

	const (
		userID uint = 1
		roleA  uint = 10
		roleB  uint = 20
	)

	users.On("GetByID", ctx, userID).Return(userWithTenant(userID, 5), nil)
	assign.On("GetByUserID", ctx, userID).Return([]rolemap.RoleMap{roleMapEntry(userID, roleA)}, nil)

	// Both cache lookups miss (roleB is visited within the same decomposeRoles call).
	c.On("Get", ctx, cacheKeyFor(roleA)).Return("", cache.ErrNotFound)
	c.On("Get", ctx, cacheKeyFor(roleB)).Return("", cache.ErrNotFound)

	// Role A points at role B; role B points back at role A (cycle).
	ra.On("GetAccess", ctx, roleA).Return([]role.RoleAccess{roleAccess(roleA, roleB)}, nil)
	ra.On("GetAccess", ctx, roleB).Return([]role.RoleAccess{roleAccess(roleB, roleA)}, nil)

	// cache.Set may or may not be called depending on whether any perm IDs
	// were collected; accept any call.
	c.On("Set", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil).Maybe()

	// No permissions are ever resolved so GetByIDs should not be called;
	// if it were called the test would fail via unexpected call.

	resp, err := svc.CanAccess(ctx, &app.CanAccessRequest{
		TenantID:     5,
		UserID:       userID,
		ResourceType: "doc",
		ResourceID:   "1",
		AccessLevel:  permission.AccessLevelRead,
	})

	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.False(t, resp.Allowed)
}

// ---------------------------------------------------------------------------
// Test 12 — user has two roles; request matches the second role's permission.
// ---------------------------------------------------------------------------

func TestCanAccess_MultipleRoles(t *testing.T) {
	users := &mockUserReader{}
	assign := &mockRoleAssignmentReader{}
	ra := &mockRoleAccessReader{}
	perms := &mockPermBatchReader{}
	c := cachemock.NewMockCache(t)

	svc := newSvc(t, users, assign, ra, perms, c)
	ctx := context.Background()

	const (
		userID      uint = 1
		adminRoleID uint = 10
		viewRoleID  uint = 20
		adminPermID uint = 100 // doc/* admin
		viewPermID  uint = 200 // invoice/* read
	)

	users.On("GetByID", ctx, userID).Return(userWithTenant(userID, 5), nil)
	assign.On("GetByUserID", ctx, userID).Return([]rolemap.RoleMap{
		roleMapEntry(userID, adminRoleID),
		roleMapEntry(userID, viewRoleID),
	}, nil)

	// Cache misses for both roles.
	c.On("Get", ctx, cacheKeyFor(adminRoleID)).Return("", cache.ErrNotFound)
	c.On("Get", ctx, cacheKeyFor(viewRoleID)).Return("", cache.ErrNotFound)

	ra.On("GetAccess", ctx, adminRoleID).Return([]role.RoleAccess{permAccess(adminRoleID, adminPermID)}, nil)
	ra.On("GetAccess", ctx, viewRoleID).Return([]role.RoleAccess{permAccess(viewRoleID, viewPermID)}, nil)

	c.On("Set", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil).Maybe()

	// DB call receives both IDs plus the resource context. Slice order is
	// non-deterministic (map iteration) so IDs are matched with a set check.
	// The mock simulates the DB returning only the matching permission.
	perms.On("GetMatchingByIDsAndResource",
		ctx,
		mock.MatchedBy(func(ids []uint) bool {
			if len(ids) != 2 {
				return false
			}
			seen := make(map[uint]bool, 2)
			for _, id := range ids {
				seen[id] = true
			}
			return seen[adminPermID] && seen[viewPermID]
		}),
		"invoice",
		"123",
		mock.MatchedBy(func(levels []permission.AccessLevel) bool { return len(levels) > 0 }),
	).Return(
		[]permission.Permission{makePermission(viewPermID, "invoice", "*", permission.AccessLevelRead)},
		nil,
	)

	resp, err := svc.CanAccess(ctx, &app.CanAccessRequest{
		TenantID:     5,
		UserID:       userID,
		ResourceType: "invoice",
		ResourceID:   "123",
		AccessLevel:  permission.AccessLevelRead,
	})

	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.True(t, resp.Allowed)
}
