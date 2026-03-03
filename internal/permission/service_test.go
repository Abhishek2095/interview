package permission_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Abhishek2095/interview/internal/permission"
	"github.com/Abhishek2095/interview/pkg/logger/loggermock"
)

// ---------------------------------------------------------------------------
// mockPermRepo — inline mock for PermissionRepository
// ---------------------------------------------------------------------------

type mockPermRepo struct {
	createFn      func(ctx context.Context, p *permission.Permission) error
	getByIDFn     func(ctx context.Context, id uint) (*permission.Permission, error)
	getByIDsFn    func(ctx context.Context, ids []uint) ([]permission.Permission, error)
	getByTenantFn func(ctx context.Context, tenantID uint) ([]permission.Permission, error)
	updateFn      func(ctx context.Context, p *permission.Permission) error
	deleteFn      func(ctx context.Context, id uint) error
	listFn        func(ctx context.Context) ([]permission.Permission, error)
}

func (m *mockPermRepo) Create(ctx context.Context, p *permission.Permission) error {
	return m.createFn(ctx, p)
}

func (m *mockPermRepo) GetByID(ctx context.Context, id uint) (*permission.Permission, error) {
	return m.getByIDFn(ctx, id)
}

func (m *mockPermRepo) GetByIDs(ctx context.Context, ids []uint) ([]permission.Permission, error) {
	return m.getByIDsFn(ctx, ids)
}

func (m *mockPermRepo) GetByTenantID(ctx context.Context, tenantID uint) ([]permission.Permission, error) {
	return m.getByTenantFn(ctx, tenantID)
}

func (m *mockPermRepo) Update(ctx context.Context, p *permission.Permission) error {
	return m.updateFn(ctx, p)
}

func (m *mockPermRepo) Delete(ctx context.Context, id uint) error {
	return m.deleteFn(ctx, id)
}

func (m *mockPermRepo) List(ctx context.Context) ([]permission.Permission, error) {
	return m.listFn(ctx)
}

// ---------------------------------------------------------------------------
// helpers
// ---------------------------------------------------------------------------

func validPerm() *permission.Permission {
	return &permission.Permission{
		Name:         "read-doc",
		TenantID:     1,
		ResourceType: "doc",
		ResourceID:   "abc",
		AccessLevel:  permission.AccessLevelRead,
	}
}

// ---------------------------------------------------------------------------
// TestPermissionService_Create
// ---------------------------------------------------------------------------

func TestPermissionService_Create(t *testing.T) {
	repoErr := errors.New("repo error")

	tests := []struct {
		name    string
		perm    *permission.Permission
		repoFn  func(ctx context.Context, p *permission.Permission) error
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid permission",
			perm: validPerm(),
			repoFn: func(ctx context.Context, p *permission.Permission) error {
				return nil
			},
			wantErr: false,
		},
		{
			name: "missing Name validation error",
			perm: &permission.Permission{
				TenantID:     1,
				ResourceType: "doc",
				ResourceID:   "abc",
				AccessLevel:  permission.AccessLevelRead,
			},
			repoFn:  nil, // should not be called
			wantErr: true,
			errMsg:  "Name",
		},
		{
			name: "invalid AccessLevel validation error",
			perm: &permission.Permission{
				Name:         "p",
				TenantID:     1,
				ResourceType: "doc",
				ResourceID:   "abc",
				AccessLevel:  "superuser",
			},
			repoFn:  nil,
			wantErr: true,
			errMsg:  "AccessLevel",
		},
		{
			name: "repo error",
			perm: validPerm(),
			repoFn: func(ctx context.Context, p *permission.Permission) error {
				return repoErr
			},
			wantErr: true,
			errMsg:  "repo error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			repo := &mockPermRepo{
				createFn: func(ctx context.Context, p *permission.Permission) error {
					called = true
					if tt.repoFn != nil {
						return tt.repoFn(ctx, p)
					}
					return nil
				},
			}
			log := loggermock.NewMockLogger(t)
			svc := permission.NewPermissionService(repo, log)

			err := svc.Create(context.Background(), tt.perm)

			if tt.wantErr {
				assert.Error(t, err)
				if tt.errMsg != "" {
					assert.Contains(t, err.Error(), tt.errMsg)
				}
				// validation errors must not reach the repo
				if tt.repoFn == nil {
					assert.False(t, called)
				}
			} else {
				assert.NoError(t, err)
				assert.True(t, called)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// TestPermissionService_GetByID
// ---------------------------------------------------------------------------

func TestPermissionService_GetByID(t *testing.T) {
	want := validPerm()
	want.ID = 42

	tests := []struct {
		name    string
		id      uint
		repoFn  func(ctx context.Context, id uint) (*permission.Permission, error)
		want    *permission.Permission
		wantErr bool
	}{
		{
			name: "success",
			id:   42,
			repoFn: func(ctx context.Context, id uint) (*permission.Permission, error) {
				return want, nil
			},
			want:    want,
			wantErr: false,
		},
		{
			name: "error",
			id:   99,
			repoFn: func(ctx context.Context, id uint) (*permission.Permission, error) {
				return nil, errors.New("not found")
			},
			want:    nil,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockPermRepo{getByIDFn: tt.repoFn}
			log := loggermock.NewMockLogger(t)
			svc := permission.NewPermissionService(repo, log)

			got, err := svc.GetByID(context.Background(), tt.id)
			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, got)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// TestPermissionService_GetByIDs
// ---------------------------------------------------------------------------

func TestPermissionService_GetByIDs(t *testing.T) {
	p1 := *validPerm()
	p1.ID = 1
	p2 := *validPerm()
	p2.ID = 2
	p2.Name = "write-doc"
	p2.AccessLevel = permission.AccessLevelWrite

	tests := []struct {
		name    string
		ids     []uint
		repoFn  func(ctx context.Context, ids []uint) ([]permission.Permission, error)
		wantLen int
		wantErr bool
	}{
		{
			name: "success with IDs",
			ids:  []uint{1, 2},
			repoFn: func(ctx context.Context, ids []uint) ([]permission.Permission, error) {
				return []permission.Permission{p1, p2}, nil
			},
			wantLen: 2,
			wantErr: false,
		},
		{
			name: "empty IDs",
			ids:  []uint{},
			repoFn: func(ctx context.Context, ids []uint) ([]permission.Permission, error) {
				return []permission.Permission{}, nil
			},
			wantLen: 0,
			wantErr: false,
		},
		{
			name: "error",
			ids:  []uint{1},
			repoFn: func(ctx context.Context, ids []uint) ([]permission.Permission, error) {
				return nil, errors.New("db error")
			},
			wantLen: 0,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockPermRepo{getByIDsFn: tt.repoFn}
			log := loggermock.NewMockLogger(t)
			svc := permission.NewPermissionService(repo, log)

			got, err := svc.GetByIDs(context.Background(), tt.ids)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Len(t, got, tt.wantLen)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// TestPermissionService_Update
// ---------------------------------------------------------------------------

func TestPermissionService_Update(t *testing.T) {
	tests := []struct {
		name    string
		perm    *permission.Permission
		repoFn  func(ctx context.Context, p *permission.Permission) error
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid update",
			perm: validPerm(),
			repoFn: func(ctx context.Context, p *permission.Permission) error {
				return nil
			},
			wantErr: false,
		},
		{
			name: "validation error missing TenantID",
			perm: &permission.Permission{
				Name:         "p",
				ResourceType: "doc",
				ResourceID:   "1",
				AccessLevel:  permission.AccessLevelRead,
				// TenantID intentionally zero (required)
			},
			repoFn:  nil,
			wantErr: true,
			errMsg:  "TenantID",
		},
		{
			name: "repo error",
			perm: validPerm(),
			repoFn: func(ctx context.Context, p *permission.Permission) error {
				return errors.New("update failed")
			},
			wantErr: true,
			errMsg:  "update failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			repo := &mockPermRepo{
				updateFn: func(ctx context.Context, p *permission.Permission) error {
					called = true
					if tt.repoFn != nil {
						return tt.repoFn(ctx, p)
					}
					return nil
				},
			}
			log := loggermock.NewMockLogger(t)
			svc := permission.NewPermissionService(repo, log)

			err := svc.Update(context.Background(), tt.perm)
			if tt.wantErr {
				assert.Error(t, err)
				if tt.errMsg != "" {
					assert.Contains(t, err.Error(), tt.errMsg)
				}
				if tt.repoFn == nil {
					assert.False(t, called)
				}
			} else {
				assert.NoError(t, err)
				assert.True(t, called)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// TestPermissionService_Delete
// ---------------------------------------------------------------------------

func TestPermissionService_Delete(t *testing.T) {
	tests := []struct {
		name    string
		id      uint
		repoFn  func(ctx context.Context, id uint) error
		wantErr bool
	}{
		{
			name: "success",
			id:   1,
			repoFn: func(ctx context.Context, id uint) error {
				return nil
			},
			wantErr: false,
		},
		{
			name: "error",
			id:   2,
			repoFn: func(ctx context.Context, id uint) error {
				return errors.New("delete error")
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockPermRepo{deleteFn: tt.repoFn}
			log := loggermock.NewMockLogger(t)
			svc := permission.NewPermissionService(repo, log)

			err := svc.Delete(context.Background(), tt.id)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// TestPermissionService_List
// ---------------------------------------------------------------------------

func TestPermissionService_List(t *testing.T) {
	p1 := *validPerm()
	p1.ID = 1
	p2 := *validPerm()
	p2.ID = 2

	tests := []struct {
		name    string
		repoFn  func(ctx context.Context) ([]permission.Permission, error)
		wantLen int
		wantErr bool
	}{
		{
			name: "list returned",
			repoFn: func(ctx context.Context) ([]permission.Permission, error) {
				return []permission.Permission{p1, p2}, nil
			},
			wantLen: 2,
			wantErr: false,
		},
		{
			name: "error",
			repoFn: func(ctx context.Context) ([]permission.Permission, error) {
				return nil, errors.New("list error")
			},
			wantLen: 0,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockPermRepo{listFn: tt.repoFn}
			log := loggermock.NewMockLogger(t)
			svc := permission.NewPermissionService(repo, log)

			got, err := svc.List(context.Background())
			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, got)
			} else {
				require.NoError(t, err)
				assert.Len(t, got, tt.wantLen)
			}
		})
	}
}
