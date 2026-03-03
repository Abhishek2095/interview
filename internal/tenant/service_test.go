package tenant_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Abhishek2095/interview/internal/tenant"
	"github.com/Abhishek2095/interview/pkg/logger/loggermock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// mockTenantRepo is an inline testify/mock implementation of tenant.TenantRepository.
type mockTenantRepo struct {
	mock.Mock
}

func (m *mockTenantRepo) Create(ctx context.Context, t *tenant.Tenant) error {
	return m.Called(ctx, t).Error(0)
}

func (m *mockTenantRepo) GetByID(ctx context.Context, id uint) (*tenant.Tenant, error) {
	args := m.Called(ctx, id)
	v := args.Get(0)
	if v == nil {
		return nil, args.Error(1)
	}
	return v.(*tenant.Tenant), args.Error(1)
}

func (m *mockTenantRepo) Update(ctx context.Context, t *tenant.Tenant) error {
	return m.Called(ctx, t).Error(0)
}

func (m *mockTenantRepo) Delete(ctx context.Context, id uint) error {
	return m.Called(ctx, id).Error(0)
}

func (m *mockTenantRepo) List(ctx context.Context) ([]tenant.Tenant, error) {
	args := m.Called(ctx)
	v := args.Get(0)
	if v == nil {
		return nil, args.Error(1)
	}
	return v.([]tenant.Tenant), args.Error(1)
}

func TestTenantService_Create(t *testing.T) {
	tests := []struct {
		name      string
		input     *tenant.Tenant
		setupRepo func(r *mockTenantRepo)
		wantErr   bool
		repoCall  bool
	}{
		{
			name:  "success - valid input, repo called",
			input: &tenant.Tenant{Name: "Acme Corp"},
			setupRepo: func(r *mockTenantRepo) {
				r.On("Create", mock.Anything, mock.AnythingOfType("*tenant.Tenant")).
					Return(nil).Once()
			},
			wantErr:  false,
			repoCall: true,
		},
		{
			name:      "validation error - missing Name, repo NOT called",
			input:     &tenant.Tenant{Name: ""},
			setupRepo: func(r *mockTenantRepo) {},
			wantErr:   true,
			repoCall:  false,
		},
		{
			name:  "repo error propagated",
			input: &tenant.Tenant{Name: "Acme Corp"},
			setupRepo: func(r *mockTenantRepo) {
				r.On("Create", mock.Anything, mock.AnythingOfType("*tenant.Tenant")).
					Return(errors.New("db unavailable")).Once()
			},
			wantErr:  true,
			repoCall: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockTenantRepo{}
			tt.setupRepo(repo)
			log := loggermock.NewMockLogger(t)

			svc := tenant.NewTenantService(repo, log)
			err := svc.Create(context.Background(), tt.input)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			repo.AssertExpectations(t)
		})
	}
}

func TestTenantService_GetByID(t *testing.T) {
	tests := []struct {
		name      string
		id        uint
		setupRepo func(r *mockTenantRepo)
		wantErr   bool
		wantName  string
	}{
		{
			name: "success",
			id:   1,
			setupRepo: func(r *mockTenantRepo) {
				r.On("GetByID", mock.Anything, uint(1)).
					Return(&tenant.Tenant{Name: "Acme Corp"}, nil).Once()
			},
			wantErr:  false,
			wantName: "Acme Corp",
		},
		{
			name: "repo error propagated",
			id:   99,
			setupRepo: func(r *mockTenantRepo) {
				r.On("GetByID", mock.Anything, uint(99)).
					Return(nil, errors.New("not found")).Once()
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockTenantRepo{}
			tt.setupRepo(repo)
			log := loggermock.NewMockLogger(t)

			svc := tenant.NewTenantService(repo, log)
			result, err := svc.GetByID(context.Background(), tt.id)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				require.NoError(t, err)
				require.NotNil(t, result)
				assert.Equal(t, tt.wantName, result.Name)
			}
			repo.AssertExpectations(t)
		})
	}
}

func TestTenantService_Update(t *testing.T) {
	tests := []struct {
		name      string
		input     *tenant.Tenant
		setupRepo func(r *mockTenantRepo)
		wantErr   bool
	}{
		{
			name:  "success - valid input",
			input: &tenant.Tenant{Name: "Updated Corp"},
			setupRepo: func(r *mockTenantRepo) {
				r.On("Update", mock.Anything, mock.AnythingOfType("*tenant.Tenant")).
					Return(nil).Once()
			},
			wantErr: false,
		},
		{
			name:      "validation error - empty Name",
			input:     &tenant.Tenant{Name: ""},
			setupRepo: func(r *mockTenantRepo) {},
			wantErr:   true,
		},
		{
			name:  "repo error propagated",
			input: &tenant.Tenant{Name: "Updated Corp"},
			setupRepo: func(r *mockTenantRepo) {
				r.On("Update", mock.Anything, mock.AnythingOfType("*tenant.Tenant")).
					Return(errors.New("update failed")).Once()
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockTenantRepo{}
			tt.setupRepo(repo)
			log := loggermock.NewMockLogger(t)

			svc := tenant.NewTenantService(repo, log)
			err := svc.Update(context.Background(), tt.input)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			repo.AssertExpectations(t)
		})
	}
}

func TestTenantService_Delete(t *testing.T) {
	tests := []struct {
		name      string
		id        uint
		setupRepo func(r *mockTenantRepo)
		wantErr   bool
	}{
		{
			name: "success",
			id:   1,
			setupRepo: func(r *mockTenantRepo) {
				r.On("Delete", mock.Anything, uint(1)).
					Return(nil).Once()
			},
			wantErr: false,
		},
		{
			name: "repo error propagated",
			id:   1,
			setupRepo: func(r *mockTenantRepo) {
				r.On("Delete", mock.Anything, uint(1)).
					Return(errors.New("delete failed")).Once()
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockTenantRepo{}
			tt.setupRepo(repo)
			log := loggermock.NewMockLogger(t)

			svc := tenant.NewTenantService(repo, log)
			err := svc.Delete(context.Background(), tt.id)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			repo.AssertExpectations(t)
		})
	}
}

func TestTenantService_List(t *testing.T) {
	tests := []struct {
		name      string
		setupRepo func(r *mockTenantRepo)
		wantErr   bool
		wantLen   int
	}{
		{
			name: "returns list",
			setupRepo: func(r *mockTenantRepo) {
				r.On("List", mock.Anything).
					Return([]tenant.Tenant{
						{Name: "Tenant A"},
						{Name: "Tenant B"},
					}, nil).Once()
			},
			wantErr: false,
			wantLen: 2,
		},
		{
			name: "repo error propagated",
			setupRepo: func(r *mockTenantRepo) {
				r.On("List", mock.Anything).
					Return(nil, errors.New("list failed")).Once()
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockTenantRepo{}
			tt.setupRepo(repo)
			log := loggermock.NewMockLogger(t)

			svc := tenant.NewTenantService(repo, log)
			results, err := svc.List(context.Background())

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, results)
			} else {
				require.NoError(t, err)
				assert.Len(t, results, tt.wantLen)
			}
			repo.AssertExpectations(t)
		})
	}
}
