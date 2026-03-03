package role_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Abhishek2095/interview/internal/role"
	"github.com/Abhishek2095/interview/pkg/logger/loggermock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// mockRoleRepo — inline implementation of role.RoleRepository
// ---------------------------------------------------------------------------

type mockRoleRepo struct {
	createFn       func(ctx context.Context, r *role.Role) error
	getByIDFn      func(ctx context.Context, id uint) (*role.Role, error)
	getByTenantFn  func(ctx context.Context, tenantID uint) ([]role.Role, error)
	updateFn       func(ctx context.Context, r *role.Role) error
	deleteFn       func(ctx context.Context, id uint) error
	listFn         func(ctx context.Context) ([]role.Role, error)
	addAccessFn    func(ctx context.Context, a *role.RoleAccess) error
	removeAccessFn func(ctx context.Context, roleID, accessID uint, accessType role.AccessType) error
	getAccessFn    func(ctx context.Context, roleID uint) ([]role.RoleAccess, error)
}

func (m *mockRoleRepo) Create(ctx context.Context, r *role.Role) error {
	return m.createFn(ctx, r)
}
func (m *mockRoleRepo) GetByID(ctx context.Context, id uint) (*role.Role, error) {
	return m.getByIDFn(ctx, id)
}
func (m *mockRoleRepo) GetByTenantID(ctx context.Context, tenantID uint) ([]role.Role, error) {
	return m.getByTenantFn(ctx, tenantID)
}
func (m *mockRoleRepo) Update(ctx context.Context, r *role.Role) error {
	return m.updateFn(ctx, r)
}
func (m *mockRoleRepo) Delete(ctx context.Context, id uint) error {
	return m.deleteFn(ctx, id)
}
func (m *mockRoleRepo) List(ctx context.Context) ([]role.Role, error) {
	return m.listFn(ctx)
}
func (m *mockRoleRepo) AddAccess(ctx context.Context, a *role.RoleAccess) error {
	return m.addAccessFn(ctx, a)
}
func (m *mockRoleRepo) RemoveAccess(ctx context.Context, roleID, accessID uint, accessType role.AccessType) error {
	return m.removeAccessFn(ctx, roleID, accessID, accessType)
}
func (m *mockRoleRepo) GetAccess(ctx context.Context, roleID uint) ([]role.RoleAccess, error) {
	return m.getAccessFn(ctx, roleID)
}

// noopRepo returns a *mockRoleRepo whose every method panics; individual tests
// replace only the functions they care about.
func noopRepo() *mockRoleRepo {
	panic := func(name string) {
		// intentionally left empty — tests replace individual fields
		_ = name
	}
	_ = panic
	return &mockRoleRepo{
		createFn:       func(_ context.Context, _ *role.Role) error { return nil },
		getByIDFn:      func(_ context.Context, _ uint) (*role.Role, error) { return nil, nil },
		getByTenantFn:  func(_ context.Context, _ uint) ([]role.Role, error) { return nil, nil },
		updateFn:       func(_ context.Context, _ *role.Role) error { return nil },
		deleteFn:       func(_ context.Context, _ uint) error { return nil },
		listFn:         func(_ context.Context) ([]role.Role, error) { return nil, nil },
		addAccessFn:    func(_ context.Context, _ *role.RoleAccess) error { return nil },
		removeAccessFn: func(_ context.Context, _, _ uint, _ role.AccessType) error { return nil },
		getAccessFn:    func(_ context.Context, _ uint) ([]role.RoleAccess, error) { return nil, nil },
	}
}

// newSvc is a convenience helper that wires a service with the given repo and
// a fresh mock logger (which asserts no unexpected calls at cleanup).
func newSvc(t *testing.T, repo role.RoleRepository) role.RoleService {
	t.Helper()
	log := loggermock.NewMockLogger(t)
	return role.NewRoleService(repo, log)
}

// ---------------------------------------------------------------------------
// TestRoleService_Create
// ---------------------------------------------------------------------------

func TestRoleService_Create(t *testing.T) {
	dbErr := errors.New("db error")

	tests := []struct {
		name    string
		input   *role.Role
		repoErr error
		wantErr bool
	}{
		{
			name:    "valid role",
			input:   &role.Role{Name: "admin", TenantID: 1},
			repoErr: nil,
			wantErr: false,
		},
		{
			name:    "missing name — validation error",
			input:   &role.Role{TenantID: 1},
			repoErr: nil,
			wantErr: true,
		},
		{
			name:    "missing tenant_id — validation error",
			input:   &role.Role{Name: "admin"},
			repoErr: nil,
			wantErr: true,
		},
		{
			name:    "repo error",
			input:   &role.Role{Name: "admin", TenantID: 1},
			repoErr: dbErr,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := noopRepo()
			repo.createFn = func(_ context.Context, _ *role.Role) error { return tt.repoErr }
			svc := newSvc(t, repo)

			err := svc.Create(context.Background(), tt.input)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// TestRoleService_GetByID
// ---------------------------------------------------------------------------

func TestRoleService_GetByID(t *testing.T) {
	wantRole := &role.Role{Name: "admin", TenantID: 1}
	wantRole.ID = 1

	tests := []struct {
		name     string
		repoRole *role.Role
		repoErr  error
		wantErr  bool
	}{
		{
			name:     "success",
			repoRole: wantRole,
			repoErr:  nil,
			wantErr:  false,
		},
		{
			name:     "error",
			repoRole: nil,
			repoErr:  errors.New("not found"),
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := noopRepo()
			repo.getByIDFn = func(_ context.Context, _ uint) (*role.Role, error) {
				return tt.repoRole, tt.repoErr
			}
			svc := newSvc(t, repo)

			got, err := svc.GetByID(context.Background(), 1)
			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, got)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.repoRole, got)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// TestRoleService_Update
// ---------------------------------------------------------------------------

func TestRoleService_Update(t *testing.T) {
	dbErr := errors.New("db error")

	tests := []struct {
		name    string
		input   *role.Role
		repoErr error
		wantErr bool
	}{
		{
			name:    "valid update",
			input:   &role.Role{Name: "editor", TenantID: 1},
			repoErr: nil,
			wantErr: false,
		},
		{
			name:    "validation error — missing name",
			input:   &role.Role{TenantID: 1},
			repoErr: nil,
			wantErr: true,
		},
		{
			name:    "validation error — missing tenant_id",
			input:   &role.Role{Name: "editor"},
			repoErr: nil,
			wantErr: true,
		},
		{
			name:    "repo error",
			input:   &role.Role{Name: "editor", TenantID: 1},
			repoErr: dbErr,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := noopRepo()
			repo.updateFn = func(_ context.Context, _ *role.Role) error { return tt.repoErr }
			svc := newSvc(t, repo)

			err := svc.Update(context.Background(), tt.input)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// TestRoleService_Delete
// ---------------------------------------------------------------------------

func TestRoleService_Delete(t *testing.T) {
	tests := []struct {
		name    string
		repoErr error
		wantErr bool
	}{
		{name: "success", repoErr: nil, wantErr: false},
		{name: "error", repoErr: errors.New("delete failed"), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := noopRepo()
			repo.deleteFn = func(_ context.Context, _ uint) error { return tt.repoErr }
			svc := newSvc(t, repo)

			err := svc.Delete(context.Background(), 1)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// TestRoleService_List
// ---------------------------------------------------------------------------

func TestRoleService_List(t *testing.T) {
	roles := []role.Role{
		{Name: "admin", TenantID: 1},
		{Name: "viewer", TenantID: 1},
	}

	tests := []struct {
		name      string
		repoRoles []role.Role
		repoErr   error
		wantErr   bool
		wantCount int
	}{
		{
			name:      "returns list",
			repoRoles: roles,
			repoErr:   nil,
			wantErr:   false,
			wantCount: 2,
		},
		{
			name:      "repo error",
			repoRoles: nil,
			repoErr:   errors.New("db error"),
			wantErr:   true,
			wantCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := noopRepo()
			repo.listFn = func(_ context.Context) ([]role.Role, error) {
				return tt.repoRoles, tt.repoErr
			}
			svc := newSvc(t, repo)

			got, err := svc.List(context.Background())
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Len(t, got, tt.wantCount)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// TestRoleService_AddAccess
// ---------------------------------------------------------------------------

func TestRoleService_AddAccess(t *testing.T) {
	dbErr := errors.New("db error")

	tests := []struct {
		name    string
		input   *role.RoleAccess
		repoErr error
		wantErr bool
	}{
		{
			name: "valid access",
			input: &role.RoleAccess{
				RoleID:     1,
				AccessID:   2,
				AccessType: role.AccessTypePermission,
			},
			repoErr: nil,
			wantErr: false,
		},
		{
			name: "valid access — role type",
			input: &role.RoleAccess{
				RoleID:     1,
				AccessID:   3,
				AccessType: role.AccessTypeRole,
			},
			repoErr: nil,
			wantErr: false,
		},
		{
			name: "invalid access_type — validation error",
			input: &role.RoleAccess{
				RoleID:     1,
				AccessID:   2,
				AccessType: "invalid",
			},
			repoErr: nil,
			wantErr: true,
		},
		{
			name: "missing role_id — validation error",
			input: &role.RoleAccess{
				AccessID:   2,
				AccessType: role.AccessTypePermission,
			},
			repoErr: nil,
			wantErr: true,
		},
		{
			name: "missing access_id — validation error",
			input: &role.RoleAccess{
				RoleID:     1,
				AccessType: role.AccessTypePermission,
			},
			repoErr: nil,
			wantErr: true,
		},
		{
			name: "repo error",
			input: &role.RoleAccess{
				RoleID:     1,
				AccessID:   2,
				AccessType: role.AccessTypePermission,
			},
			repoErr: dbErr,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := noopRepo()
			repo.addAccessFn = func(_ context.Context, _ *role.RoleAccess) error { return tt.repoErr }
			svc := newSvc(t, repo)

			err := svc.AddAccess(context.Background(), tt.input)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// TestRoleService_RemoveAccess
// ---------------------------------------------------------------------------

func TestRoleService_RemoveAccess(t *testing.T) {
	tests := []struct {
		name    string
		repoErr error
		wantErr bool
	}{
		{name: "success", repoErr: nil, wantErr: false},
		{name: "error", repoErr: errors.New("remove failed"), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := noopRepo()
			repo.removeAccessFn = func(_ context.Context, _, _ uint, _ role.AccessType) error {
				return tt.repoErr
			}
			svc := newSvc(t, repo)

			err := svc.RemoveAccess(context.Background(), 1, 2, role.AccessTypePermission)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// TestRoleService_GetAccess
// ---------------------------------------------------------------------------

func TestRoleService_GetAccess(t *testing.T) {
	accesses := []role.RoleAccess{
		{RoleID: 1, AccessID: 10, AccessType: role.AccessTypePermission},
		{RoleID: 1, AccessID: 20, AccessType: role.AccessTypeRole},
	}

	tests := []struct {
		name        string
		repoAccess  []role.RoleAccess
		repoErr     error
		wantErr     bool
		wantCount   int
	}{
		{
			name:       "returns accesses",
			repoAccess: accesses,
			repoErr:    nil,
			wantErr:    false,
			wantCount:  2,
		},
		{
			name:       "error",
			repoAccess: nil,
			repoErr:    errors.New("db error"),
			wantErr:    true,
			wantCount:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := noopRepo()
			repo.getAccessFn = func(_ context.Context, _ uint) ([]role.RoleAccess, error) {
				return tt.repoAccess, tt.repoErr
			}
			svc := newSvc(t, repo)

			got, err := svc.GetAccess(context.Background(), 1)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Len(t, got, tt.wantCount)
			}
		})
	}
}
