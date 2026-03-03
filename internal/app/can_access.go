package app

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/go-playground/validator/v10"

	"github.com/Abhishek2095/interview/internal/permission"
	"github.com/Abhishek2095/interview/internal/role"
	"github.com/Abhishek2095/interview/internal/rolemap"
	"github.com/Abhishek2095/interview/internal/user"
	"github.com/Abhishek2095/interview/pkg/cache"
	"github.com/Abhishek2095/interview/pkg/logger"
)

var validate = validator.New()

// Minimal interfaces defined locally so the app layer is testable
// without depending on concrete service/repo implementations.

type userReader interface {
	GetByID(ctx context.Context, id uint) (*user.User, error)
}

type roleAssignmentReader interface {
	GetByUserID(ctx context.Context, userID uint) ([]rolemap.RoleMap, error)
}

type roleAccessReader interface {
	GetAccess(ctx context.Context, roleID uint) ([]role.RoleAccess, error)
}

// permissionBatchReader receives the full matching context so the underlying
// implementation can issue a single targeted query rather than returning all
// permissions and filtering in application code.
type permissionBatchReader interface {
	GetMatchingByIDsAndResource(
		ctx context.Context,
		ids []uint,
		resourceType string,
		resourceID string,
		accessLevels []permission.AccessLevel,
	) ([]permission.Permission, error)
}

// CanAccessRequest is the input for an authorization check.
// All fields are required; AccessLevel must be one of admin, write, read.
type CanAccessRequest struct {
	TenantID     uint                   `validate:"required"`
	UserID       uint                   `validate:"required"`
	ResourceType string                 `validate:"required"`
	ResourceID   string                 `validate:"required"`
	AccessLevel  permission.AccessLevel `validate:"required,oneof=admin write read"`
}

// CanAccessResponse is the result of an authorization check.
type CanAccessResponse struct {
	Allowed bool
}

// CanAccessService orchestrates the authorization check.
type CanAccessService struct {
	users       userReader
	assignments roleAssignmentReader
	roleAccess  roleAccessReader
	permissions permissionBatchReader
	cache       cache.Cache
	log         logger.Logger
}

func NewCanAccessService(
	users userReader,
	assignments roleAssignmentReader,
	roleAccess roleAccessReader,
	permissions permissionBatchReader,
	c cache.Cache,
	log logger.Logger,
) *CanAccessService {
	return &CanAccessService{
		users:       users,
		assignments: assignments,
		roleAccess:  roleAccess,
		permissions: permissions,
		cache:       c,
		log:         log,
	}
}

// CanAccess answers: "is this user allowed to perform this action on this resource?"
//
// Steps:
//  1. Validate the request.
//  2. Verify the user exists and belongs to the requested tenant.
//  3. Fetch the user's assigned roles.
//  4. Decompose those roles into a flat set of permission IDs (with caching).
//  5. Single DB call: filter by resource type, resource ID (exact or wildcard),
//     and all access levels that satisfy the requested level hierarchy.
func (s *CanAccessService) CanAccess(ctx context.Context, req *CanAccessRequest) (*CanAccessResponse, error) {
	// Step 1 — validate request fields before any I/O.
	if err := validate.Struct(req); err != nil {
		return nil, err
	}

	// Step 2 — user existence + tenant membership.
	u, err := s.users.GetByID(ctx, req.UserID)
	if err != nil {
		return nil, err
	}
	if u.TenantID != req.TenantID {
		return &CanAccessResponse{Allowed: false}, nil
	}

	// Step 3 — role assignments.
	assignments, err := s.assignments.GetByUserID(ctx, req.UserID)
	if err != nil {
		return nil, err
	}
	if len(assignments) == 0 {
		return &CanAccessResponse{Allowed: false}, nil
	}

	roleIDs := make([]uint, 0, len(assignments))
	for _, a := range assignments {
		roleIDs = append(roleIDs, a.RoleID)
	}

	// Step 4 — collect all permission IDs reachable from the user's roles.
	permIDs, err := s.decomposeRoles(ctx, roleIDs)
	if err != nil {
		return nil, err
	}
	if len(permIDs) == 0 {
		return &CanAccessResponse{Allowed: false}, nil
	}

	// Step 5 — one DB call: the repository applies resource_type, resource_id
	// (exact match or wildcard "*"), and access_level IN (accepted levels) filters.
	// No filtering happens in application code.
	matched, err := s.permissions.GetMatchingByIDsAndResource(
		ctx,
		permIDs,
		req.ResourceType,
		req.ResourceID,
		acceptedAccessLevels(req.AccessLevel),
	)
	if err != nil {
		return nil, err
	}

	return &CanAccessResponse{Allowed: len(matched) > 0}, nil
}

// acceptedAccessLevels returns all levels that satisfy the requested level,
// respecting the hierarchy admin ⊇ write ⊇ read. The list is passed as the
// IN clause of the permission query so the DB engine does the comparison.
func acceptedAccessLevels(requested permission.AccessLevel) []permission.AccessLevel {
	switch requested {
	case permission.AccessLevelRead:
		return []permission.AccessLevel{
			permission.AccessLevelRead,
			permission.AccessLevelWrite,
			permission.AccessLevelAdmin,
		}
	case permission.AccessLevelWrite:
		return []permission.AccessLevel{
			permission.AccessLevelWrite,
			permission.AccessLevelAdmin,
		}
	case permission.AccessLevelAdmin:
		return []permission.AccessLevel{
			permission.AccessLevelAdmin,
		}
	}
	return nil
}

// rolePermsCacheKey is the cache key for a role's fully-resolved permission IDs.
func rolePermsCacheKey(roleID uint) string {
	return fmt.Sprintf("authz:role:%d:perms", roleID)
}

// decomposeRoles resolves a slice of role IDs into a flat set of permission IDs,
// following role→role inheritance recursively. This is purely a caching/traversal
// concern — no permission filtering happens here.
//
// Each role's resolved IDs are cached individually; a visited guard prevents
// infinite loops on cyclic role graphs.
func (s *CanAccessService) decomposeRoles(ctx context.Context, roleIDs []uint) ([]uint, error) {
	permIDSet := make(map[uint]struct{})
	visited := make(map[uint]bool)

	var resolve func(roleID uint) ([]uint, error)
	resolve = func(roleID uint) ([]uint, error) {
		if visited[roleID] {
			return nil, nil
		}
		visited[roleID] = true

		// Cache hit — return previously computed IDs for this role.
		cacheKey := rolePermsCacheKey(roleID)
		if raw, err := s.cache.Get(ctx, cacheKey); err == nil {
			var ids []uint
			if err := json.Unmarshal([]byte(raw), &ids); err == nil {
				return ids, nil
			}
		}

		// Cache miss — fetch this role's direct accesses.
		accesses, err := s.roleAccess.GetAccess(ctx, roleID)
		if err != nil {
			return nil, err
		}

		localSet := make(map[uint]struct{})

		for _, a := range accesses {
			switch a.AccessType {
			case role.AccessTypePermission:
				localSet[a.AccessID] = struct{}{}

			case role.AccessTypeRole:
				inherited, err := resolve(a.AccessID)
				if err != nil {
					return nil, err
				}
				for _, id := range inherited {
					localSet[id] = struct{}{}
				}
			}
		}

		result := make([]uint, 0, len(localSet))
		for id := range localSet {
			result = append(result, id)
		}

		// Cache this role's resolved permission IDs for future lookups.
		if encoded, err := json.Marshal(result); err == nil {
			_ = s.cache.Set(ctx, cacheKey, string(encoded), 0)
		}

		return result, nil
	}

	for _, rid := range roleIDs {
		ids, err := resolve(rid)
		if err != nil {
			return nil, err
		}
		for _, id := range ids {
			permIDSet[id] = struct{}{}
		}
	}

	allIDs := make([]uint, 0, len(permIDSet))
	for id := range permIDSet {
		allIDs = append(allIDs, id)
	}

	return allIDs, nil
}
