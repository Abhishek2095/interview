package user_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Abhishek2095/interview/internal/user"
	"github.com/Abhishek2095/interview/pkg/logger/loggermock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// Inline mock for UserRepository
// ---------------------------------------------------------------------------

type mockUserRepo struct {
	createFn      func(ctx context.Context, u *user.User) error
	getByIDFn     func(ctx context.Context, id uint) (*user.User, error)
	getByTenantFn func(ctx context.Context, tenantID uint) ([]user.User, error)
	updateFn      func(ctx context.Context, u *user.User) error
	deleteFn      func(ctx context.Context, id uint) error
	listFn        func(ctx context.Context) ([]user.User, error)
}

func (m *mockUserRepo) Create(ctx context.Context, u *user.User) error {
	return m.createFn(ctx, u)
}

func (m *mockUserRepo) GetByID(ctx context.Context, id uint) (*user.User, error) {
	return m.getByIDFn(ctx, id)
}

func (m *mockUserRepo) GetByTenantID(ctx context.Context, tenantID uint) ([]user.User, error) {
	return m.getByTenantFn(ctx, tenantID)
}

func (m *mockUserRepo) Update(ctx context.Context, u *user.User) error {
	return m.updateFn(ctx, u)
}

func (m *mockUserRepo) Delete(ctx context.Context, id uint) error {
	return m.deleteFn(ctx, id)
}

func (m *mockUserRepo) List(ctx context.Context) ([]user.User, error) {
	return m.listFn(ctx)
}

// panicRepo returns a mockUserRepo whose every method panics so that tests can
// assert the repo is never called.
func panicRepo() *mockUserRepo {
	mustNotCall := func(method string) {
		panic("unexpected call to repo." + method)
	}
	return &mockUserRepo{
		createFn:      func(_ context.Context, _ *user.User) error { mustNotCall("Create"); return nil },
		getByIDFn:     func(_ context.Context, _ uint) (*user.User, error) { mustNotCall("GetByID"); return nil, nil },
		getByTenantFn: func(_ context.Context, _ uint) ([]user.User, error) { mustNotCall("GetByTenantID"); return nil, nil },
		updateFn:      func(_ context.Context, _ *user.User) error { mustNotCall("Update"); return nil },
		deleteFn:      func(_ context.Context, _ uint) error { mustNotCall("Delete"); return nil },
		listFn:        func(_ context.Context) ([]user.User, error) { mustNotCall("List"); return nil, nil },
	}
}

// ---------------------------------------------------------------------------
// TestUserService_Create
// ---------------------------------------------------------------------------

func TestUserService_Create(t *testing.T) {
	repoErr := errors.New("repo unavailable")

	tests := []struct {
		name        string
		input       *user.User
		repo        *mockUserRepo
		wantErr     bool
		errContains string
	}{
		{
			name:  "success – valid user",
			input: &user.User{Name: "Alice", TenantID: 1},
			repo: &mockUserRepo{
				createFn: func(_ context.Context, _ *user.User) error { return nil },
			},
			wantErr: false,
		},
		{
			name:        "missing Name – validation error, repo not called",
			input:       &user.User{TenantID: 1},
			repo:        panicRepo(),
			wantErr:     true,
			errContains: "Name",
		},
		{
			name:        "missing TenantID – validation error, repo not called",
			input:       &user.User{Name: "Bob"},
			repo:        panicRepo(),
			wantErr:     true,
			errContains: "TenantID",
		},
		{
			name:  "repo error propagated",
			input: &user.User{Name: "Carol", TenantID: 2},
			repo: &mockUserRepo{
				createFn: func(_ context.Context, _ *user.User) error { return repoErr },
			},
			wantErr:     true,
			errContains: repoErr.Error(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockLog := loggermock.NewMockLogger(t)
			svc := user.NewUserService(tt.repo, mockLog)

			err := svc.Create(context.Background(), tt.input)

			if tt.wantErr {
				require.Error(t, err)
				if tt.errContains != "" {
					assert.Contains(t, err.Error(), tt.errContains)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// TestUserService_GetByID
// ---------------------------------------------------------------------------

func TestUserService_GetByID(t *testing.T) {
	want := &user.User{Name: "Alice", TenantID: 1}
	repoErr := errors.New("not found")

	tests := []struct {
		name    string
		id      uint
		repo    *mockUserRepo
		wantErr bool
		wantNil bool
	}{
		{
			name: "success",
			id:   1,
			repo: &mockUserRepo{
				getByIDFn: func(_ context.Context, _ uint) (*user.User, error) { return want, nil },
			},
			wantErr: false,
			wantNil: false,
		},
		{
			name: "error propagated",
			id:   99,
			repo: &mockUserRepo{
				getByIDFn: func(_ context.Context, _ uint) (*user.User, error) { return nil, repoErr },
			},
			wantErr: true,
			wantNil: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockLog := loggermock.NewMockLogger(t)
			svc := user.NewUserService(tt.repo, mockLog)

			got, err := svc.GetByID(context.Background(), tt.id)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			if tt.wantNil {
				assert.Nil(t, got)
			} else {
				assert.Equal(t, want, got)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// TestUserService_Update
// ---------------------------------------------------------------------------

func TestUserService_Update(t *testing.T) {
	repoErr := errors.New("update conflict")

	tests := []struct {
		name        string
		input       *user.User
		repo        *mockUserRepo
		wantErr     bool
		errContains string
	}{
		{
			name:  "success – valid user",
			input: &user.User{Name: "Alice", TenantID: 1},
			repo: &mockUserRepo{
				updateFn: func(_ context.Context, _ *user.User) error { return nil },
			},
			wantErr: false,
		},
		{
			name:        "validation error – missing Name",
			input:       &user.User{TenantID: 1},
			repo:        panicRepo(),
			wantErr:     true,
			errContains: "Name",
		},
		{
			name:  "repo error propagated",
			input: &user.User{Name: "Bob", TenantID: 3},
			repo: &mockUserRepo{
				updateFn: func(_ context.Context, _ *user.User) error { return repoErr },
			},
			wantErr:     true,
			errContains: repoErr.Error(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockLog := loggermock.NewMockLogger(t)
			svc := user.NewUserService(tt.repo, mockLog)

			err := svc.Update(context.Background(), tt.input)

			if tt.wantErr {
				require.Error(t, err)
				if tt.errContains != "" {
					assert.Contains(t, err.Error(), tt.errContains)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// TestUserService_Delete
// ---------------------------------------------------------------------------

func TestUserService_Delete(t *testing.T) {
	repoErr := errors.New("delete failed")

	tests := []struct {
		name    string
		id      uint
		repo    *mockUserRepo
		wantErr bool
	}{
		{
			name: "success",
			id:   1,
			repo: &mockUserRepo{
				deleteFn: func(_ context.Context, _ uint) error { return nil },
			},
			wantErr: false,
		},
		{
			name: "error propagated",
			id:   2,
			repo: &mockUserRepo{
				deleteFn: func(_ context.Context, _ uint) error { return repoErr },
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockLog := loggermock.NewMockLogger(t)
			svc := user.NewUserService(tt.repo, mockLog)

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
// TestUserService_List
// ---------------------------------------------------------------------------

func TestUserService_List(t *testing.T) {
	allUsers := []user.User{
		{Name: "Alice", TenantID: 1},
		{Name: "Bob", TenantID: 2},
	}
	repoErr := errors.New("list failed")

	tests := []struct {
		name    string
		repo    *mockUserRepo
		wantLen int
		wantErr bool
	}{
		{
			name: "returns list",
			repo: &mockUserRepo{
				listFn: func(_ context.Context) ([]user.User, error) { return allUsers, nil },
			},
			wantLen: 2,
			wantErr: false,
		},
		{
			name: "error propagated",
			repo: &mockUserRepo{
				listFn: func(_ context.Context) ([]user.User, error) { return nil, repoErr },
			},
			wantLen: 0,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockLog := loggermock.NewMockLogger(t)
			svc := user.NewUserService(tt.repo, mockLog)

			got, err := svc.List(context.Background())

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, got)
			} else {
				assert.NoError(t, err)
				assert.Len(t, got, tt.wantLen)
			}
		})
	}
}
