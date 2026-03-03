package resource_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/Abhishek2095/interview/internal/resource"
	"github.com/Abhishek2095/interview/pkg/logger/loggermock"
)

// ---------------------------------------------------------------------------
// mockResourceRepo – inline mock implementing resource.ResourceRepository
// ---------------------------------------------------------------------------

type mockResourceRepo struct {
	mock.Mock
}

func (m *mockResourceRepo) Create(ctx context.Context, r *resource.Resource) error {
	args := m.Called(ctx, r)
	return args.Error(0)
}

func (m *mockResourceRepo) GetByID(ctx context.Context, id uint) (*resource.Resource, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*resource.Resource), args.Error(1)
}

func (m *mockResourceRepo) GetByTenantID(ctx context.Context, tenantID uint) ([]resource.Resource, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]resource.Resource), args.Error(1)
}

func (m *mockResourceRepo) Update(ctx context.Context, r *resource.Resource) error {
	args := m.Called(ctx, r)
	return args.Error(0)
}

func (m *mockResourceRepo) Delete(ctx context.Context, id uint) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *mockResourceRepo) List(ctx context.Context) ([]resource.Resource, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]resource.Resource), args.Error(1)
}

// ---------------------------------------------------------------------------
// TestResourceService_Create
// ---------------------------------------------------------------------------

func TestResourceService_Create(t *testing.T) {
	tests := []struct {
		name      string
		input     *resource.Resource
		setupMock func(repo *mockResourceRepo, log *loggermock.MockLogger)
		wantErr   bool
	}{
		{
			name: "valid resource – repo called",
			input: &resource.Resource{
				TenantID:     1,
				ResourceType: "document",
			},
			setupMock: func(repo *mockResourceRepo, log *loggermock.MockLogger) {
				repo.On("Create", mock.Anything, mock.AnythingOfType("*resource.Resource")).
					Return(nil)
			},
			wantErr: false,
		},
		{
			name: "missing TenantID – validation error",
			input: &resource.Resource{
				ResourceType: "document",
			},
			setupMock: func(repo *mockResourceRepo, log *loggermock.MockLogger) {
				log.EXPECT().Warn("resource validation failed on create", "error", mock.Anything).Once()
			},
			wantErr: true,
		},
		{
			name: "missing ResourceType – validation error",
			input: &resource.Resource{
				TenantID: 5,
			},
			setupMock: func(repo *mockResourceRepo, log *loggermock.MockLogger) {
				log.EXPECT().Warn("resource validation failed on create", "error", mock.Anything).Once()
			},
			wantErr: true,
		},
		{
			name: "repo error propagated",
			input: &resource.Resource{
				TenantID:     2,
				ResourceType: "image",
			},
			setupMock: func(repo *mockResourceRepo, log *loggermock.MockLogger) {
				repo.On("Create", mock.Anything, mock.AnythingOfType("*resource.Resource")).
					Return(errors.New("db unavailable"))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockResourceRepo{}
			log := loggermock.NewMockLogger(t)
			tt.setupMock(repo, log)

			svc := resource.NewResourceService(repo, log)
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

// ---------------------------------------------------------------------------
// TestResourceService_GetByID
// ---------------------------------------------------------------------------

func TestResourceService_GetByID(t *testing.T) {
	tests := []struct {
		name      string
		id        uint
		setupMock func(repo *mockResourceRepo)
		wantErr   bool
		wantNil   bool
	}{
		{
			name: "success",
			id:   1,
			setupMock: func(repo *mockResourceRepo) {
				repo.On("GetByID", mock.Anything, uint(1)).
					Return(&resource.Resource{TenantID: 1, ResourceType: "document"}, nil)
			},
			wantErr: false,
			wantNil: false,
		},
		{
			name: "repo error",
			id:   99,
			setupMock: func(repo *mockResourceRepo) {
				repo.On("GetByID", mock.Anything, uint(99)).
					Return(nil, errors.New("not found"))
			},
			wantErr: true,
			wantNil: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockResourceRepo{}
			log := loggermock.NewMockLogger(t)
			tt.setupMock(repo)

			svc := resource.NewResourceService(repo, log)
			got, err := svc.GetByID(context.Background(), tt.id)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			if tt.wantNil {
				assert.Nil(t, got)
			} else {
				assert.NotNil(t, got)
			}
			repo.AssertExpectations(t)
		})
	}
}

// ---------------------------------------------------------------------------
// TestResourceService_Update
// ---------------------------------------------------------------------------

func TestResourceService_Update(t *testing.T) {
	tests := []struct {
		name      string
		input     *resource.Resource
		setupMock func(repo *mockResourceRepo, log *loggermock.MockLogger)
		wantErr   bool
	}{
		{
			name: "valid update",
			input: &resource.Resource{
				TenantID:     3,
				ResourceType: "video",
			},
			setupMock: func(repo *mockResourceRepo, log *loggermock.MockLogger) {
				repo.On("Update", mock.Anything, mock.AnythingOfType("*resource.Resource")).
					Return(nil)
			},
			wantErr: false,
		},
		{
			name: "validation error – missing TenantID",
			input: &resource.Resource{
				ResourceType: "video",
			},
			setupMock: func(repo *mockResourceRepo, log *loggermock.MockLogger) {
				log.EXPECT().Warn("resource validation failed on update", "error", mock.Anything).Once()
			},
			wantErr: true,
		},
		{
			name: "validation error – missing ResourceType",
			input: &resource.Resource{
				TenantID: 4,
			},
			setupMock: func(repo *mockResourceRepo, log *loggermock.MockLogger) {
				log.EXPECT().Warn("resource validation failed on update", "error", mock.Anything).Once()
			},
			wantErr: true,
		},
		{
			name: "repo error propagated",
			input: &resource.Resource{
				TenantID:     5,
				ResourceType: "audio",
			},
			setupMock: func(repo *mockResourceRepo, log *loggermock.MockLogger) {
				repo.On("Update", mock.Anything, mock.AnythingOfType("*resource.Resource")).
					Return(errors.New("record locked"))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockResourceRepo{}
			log := loggermock.NewMockLogger(t)
			tt.setupMock(repo, log)

			svc := resource.NewResourceService(repo, log)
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

// ---------------------------------------------------------------------------
// TestResourceService_Delete
// ---------------------------------------------------------------------------

func TestResourceService_Delete(t *testing.T) {
	tests := []struct {
		name      string
		id        uint
		setupMock func(repo *mockResourceRepo)
		wantErr   bool
	}{
		{
			name: "success",
			id:   10,
			setupMock: func(repo *mockResourceRepo) {
				repo.On("Delete", mock.Anything, uint(10)).Return(nil)
			},
			wantErr: false,
		},
		{
			name: "repo error",
			id:   20,
			setupMock: func(repo *mockResourceRepo) {
				repo.On("Delete", mock.Anything, uint(20)).Return(errors.New("constraint violation"))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockResourceRepo{}
			log := loggermock.NewMockLogger(t)
			tt.setupMock(repo)

			svc := resource.NewResourceService(repo, log)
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

// ---------------------------------------------------------------------------
// TestResourceService_List
// ---------------------------------------------------------------------------

func TestResourceService_List(t *testing.T) {
	tests := []struct {
		name      string
		setupMock func(repo *mockResourceRepo)
		wantErr   bool
		wantLen   int
	}{
		{
			name: "list returned",
			setupMock: func(repo *mockResourceRepo) {
				resources := []resource.Resource{
					{TenantID: 1, ResourceType: "document"},
					{TenantID: 2, ResourceType: "image"},
				}
				repo.On("List", mock.Anything).Return(resources, nil)
			},
			wantErr: false,
			wantLen: 2,
		},
		{
			name: "repo error",
			setupMock: func(repo *mockResourceRepo) {
				repo.On("List", mock.Anything).Return(nil, errors.New("timeout"))
			},
			wantErr: true,
			wantLen: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockResourceRepo{}
			log := loggermock.NewMockLogger(t)
			tt.setupMock(repo)

			svc := resource.NewResourceService(repo, log)
			got, err := svc.List(context.Background())

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, got)
			} else {
				assert.NoError(t, err)
				assert.Len(t, got, tt.wantLen)
			}
			repo.AssertExpectations(t)
		})
	}
}
