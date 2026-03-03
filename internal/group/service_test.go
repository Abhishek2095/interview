package group_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/Abhishek2095/interview/internal/group"
	"github.com/Abhishek2095/interview/internal/group/groupmock"
	"github.com/Abhishek2095/interview/internal/platform/apperr"
)

func TestService_Create(t *testing.T) {
	tests := []struct {
		name      string
		input     group.CreateInput
		mockSetup func(*groupmock.MockGroupRepository)
		wantErr   bool
		errCheck  func(error) bool
		wantName  string
	}{
		{
			name: "success",
			input: group.CreateInput{
				Name:    "Trip to Goa",
				Members: []string{"user-1", "user-2"},
			},
			mockSetup: func(m *groupmock.MockGroupRepository) {
				m.EXPECT().Create(mock.Anything, mock.AnythingOfType("*group.Group")).
					Run(func(_ context.Context, g *group.Group) {
						assert.Equal(t, "Trip to Goa", g.Name)
						assert.Len(t, g.Members, 2)
						assert.Equal(t, "user-1", g.Members[0].UserID)
						assert.Equal(t, "user-2", g.Members[1].UserID)
					}).
					Return(nil)
			},
			wantErr:  false,
			wantName: "Trip to Goa",
		},
		{
			name: "validation error - empty name",
			input: group.CreateInput{
				Name:    "",
				Members: []string{"user-1"},
			},
			mockSetup: func(_ *groupmock.MockGroupRepository) {},
			wantErr:   true,
			errCheck:  func(err error) bool { return errors.Is(err, apperr.ErrValidation) },
		},
		{
			name: "validation error - empty members",
			input: group.CreateInput{
				Name:    "Trip to Goa",
				Members: []string{},
			},
			mockSetup: func(_ *groupmock.MockGroupRepository) {},
			wantErr:   true,
			errCheck:  func(err error) bool { return errors.Is(err, apperr.ErrValidation) },
		},
		{
			name: "repository error",
			input: group.CreateInput{
				Name:    "Trip to Goa",
				Members: []string{"user-1"},
			},
			mockSetup: func(m *groupmock.MockGroupRepository) {
				m.EXPECT().Create(mock.Anything, mock.AnythingOfType("*group.Group")).
					Return(errors.New("db connection failed"))
			},
			wantErr:  true,
			errCheck: func(err error) bool { return err.Error() == "db connection failed" },
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := groupmock.NewMockGroupRepository(t)
			tt.mockSetup(mockRepo)

			svc := group.NewService(mockRepo)
			got, err := svc.Create(context.Background(), tt.input)

			if tt.wantErr {
				assert.Error(t, err)
				if tt.errCheck != nil {
					assert.True(t, tt.errCheck(err), "error check failed: %v", err)
				}
				assert.Nil(t, got)
				return
			}

			assert.NoError(t, err)
			assert.NotNil(t, got)
			assert.Equal(t, tt.wantName, got.Name)
			assert.Len(t, got.Members, len(tt.input.Members))
		})
	}
}

func TestService_List(t *testing.T) {
	tests := []struct {
		name      string
		mockSetup func(*groupmock.MockGroupRepository)
		wantLen   int
		wantErr   bool
	}{
		{
			name: "success - returns groups",
			mockSetup: func(m *groupmock.MockGroupRepository) {
				m.EXPECT().List(mock.Anything).Return([]group.Group{
					{Name: "Group A"},
					{Name: "Group B"},
				}, nil)
			},
			wantLen: 2,
			wantErr: false,
		},
		{
			name: "success - empty list",
			mockSetup: func(m *groupmock.MockGroupRepository) {
				m.EXPECT().List(mock.Anything).Return([]group.Group{}, nil)
			},
			wantLen: 0,
			wantErr: false,
		},
		{
			name: "repository error",
			mockSetup: func(m *groupmock.MockGroupRepository) {
				m.EXPECT().List(mock.Anything).Return(nil, errors.New("db error"))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := groupmock.NewMockGroupRepository(t)
			tt.mockSetup(mockRepo)

			svc := group.NewService(mockRepo)
			got, err := svc.List(context.Background())

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, got)
				return
			}

			assert.NoError(t, err)
			assert.Len(t, got, tt.wantLen)
		})
	}
}

func TestService_GetByID(t *testing.T) {
	tests := []struct {
		name      string
		id        string
		mockSetup func(*groupmock.MockGroupRepository)
		wantErr   bool
		errCheck  func(error) bool
	}{
		{
			name: "success",
			id:   "group-1",
			mockSetup: func(m *groupmock.MockGroupRepository) {
				m.EXPECT().GetByID(mock.Anything, "group-1").Return(&group.Group{
					Name: "Trip to Goa",
					Members: []group.GroupMember{
						{UserID: "user-1"},
					},
				}, nil)
			},
			wantErr: false,
		},
		{
			name: "not found - repo returns ErrNotFound mapped to apperr.ErrNotFound",
			id:   "nonexistent",
			mockSetup: func(m *groupmock.MockGroupRepository) {
				m.EXPECT().GetByID(mock.Anything, "nonexistent").Return(nil, group.ErrNotFound)
			},
			wantErr:  true,
			errCheck: func(err error) bool { return errors.Is(err, apperr.ErrNotFound) },
		},
		{
			name: "repository error",
			id:   "group-1",
			mockSetup: func(m *groupmock.MockGroupRepository) {
				m.EXPECT().GetByID(mock.Anything, "group-1").Return(nil, errors.New("db error"))
			},
			wantErr:  true,
			errCheck: func(err error) bool { return !errors.Is(err, apperr.ErrNotFound) },
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := groupmock.NewMockGroupRepository(t)
			tt.mockSetup(mockRepo)

			svc := group.NewService(mockRepo)
			got, err := svc.GetByID(context.Background(), tt.id)

			if tt.wantErr {
				assert.Error(t, err)
				if tt.errCheck != nil {
					assert.True(t, tt.errCheck(err), "error check failed: %v", err)
				}
				assert.Nil(t, got)
				return
			}

			assert.NoError(t, err)
			assert.NotNil(t, got)
			assert.Equal(t, "Trip to Goa", got.Name)
		})
	}
}

func TestService_Update(t *testing.T) {
	tests := []struct {
		name      string
		id        string
		input     group.UpdateInput
		mockSetup func(*groupmock.MockGroupRepository)
		wantErr   bool
		errCheck  func(error) bool
		wantName  string
	}{
		{
			name: "success",
			id:   "group-1",
			input: group.UpdateInput{
				Name:    "Updated Group",
				Members: []string{"user-3", "user-4"},
			},
			mockSetup: func(m *groupmock.MockGroupRepository) {
				m.EXPECT().GetByID(mock.Anything, "group-1").Return(&group.Group{
					Name: "Old Group",
					Members: []group.GroupMember{
						{UserID: "user-1"},
					},
				}, nil)
				m.EXPECT().Update(mock.Anything, mock.AnythingOfType("*group.Group")).
					Run(func(_ context.Context, g *group.Group) {
						assert.Equal(t, "Updated Group", g.Name)
						assert.Len(t, g.Members, 2)
						assert.Equal(t, "user-3", g.Members[0].UserID)
						assert.Equal(t, "user-4", g.Members[1].UserID)
					}).
					Return(nil)
			},
			wantErr:  false,
			wantName: "Updated Group",
		},
		{
			name: "not found",
			id:   "nonexistent",
			input: group.UpdateInput{
				Name:    "Updated Group",
				Members: []string{"user-1"},
			},
			mockSetup: func(m *groupmock.MockGroupRepository) {
				m.EXPECT().GetByID(mock.Anything, "nonexistent").Return(nil, group.ErrNotFound)
			},
			wantErr:  true,
			errCheck: func(err error) bool { return errors.Is(err, apperr.ErrNotFound) },
		},
		{
			name: "validation error - empty name",
			id:   "group-1",
			input: group.UpdateInput{
				Name:    "",
				Members: []string{"user-1"},
			},
			mockSetup: func(m *groupmock.MockGroupRepository) {
				m.EXPECT().GetByID(mock.Anything, "group-1").Return(&group.Group{
					Name: "Old Group",
				}, nil)
			},
			wantErr:  true,
			errCheck: func(err error) bool { return errors.Is(err, apperr.ErrValidation) },
		},
		{
			name: "repository error on save",
			id:   "group-1",
			input: group.UpdateInput{
				Name:    "Updated Group",
				Members: []string{"user-1"},
			},
			mockSetup: func(m *groupmock.MockGroupRepository) {
				m.EXPECT().GetByID(mock.Anything, "group-1").Return(&group.Group{
					Name: "Old Group",
				}, nil)
				m.EXPECT().Update(mock.Anything, mock.AnythingOfType("*group.Group")).
					Return(errors.New("db error"))
			},
			wantErr:  true,
			errCheck: func(err error) bool { return err.Error() == "db error" },
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := groupmock.NewMockGroupRepository(t)
			tt.mockSetup(mockRepo)

			svc := group.NewService(mockRepo)
			got, err := svc.Update(context.Background(), tt.id, tt.input)

			if tt.wantErr {
				assert.Error(t, err)
				if tt.errCheck != nil {
					assert.True(t, tt.errCheck(err), "error check failed: %v", err)
				}
				assert.Nil(t, got)
				return
			}

			assert.NoError(t, err)
			assert.NotNil(t, got)
			assert.Equal(t, tt.wantName, got.Name)
		})
	}
}

func TestService_Delete(t *testing.T) {
	tests := []struct {
		name      string
		id        string
		mockSetup func(*groupmock.MockGroupRepository)
		wantErr   bool
		errCheck  func(error) bool
	}{
		{
			name: "success",
			id:   "group-1",
			mockSetup: func(m *groupmock.MockGroupRepository) {
				m.EXPECT().GetByID(mock.Anything, "group-1").Return(&group.Group{
					Name: "Trip to Goa",
				}, nil)
				m.EXPECT().Delete(mock.Anything, "group-1").Return(nil)
			},
			wantErr: false,
		},
		{
			name: "not found",
			id:   "nonexistent",
			mockSetup: func(m *groupmock.MockGroupRepository) {
				m.EXPECT().GetByID(mock.Anything, "nonexistent").Return(nil, group.ErrNotFound)
			},
			wantErr:  true,
			errCheck: func(err error) bool { return errors.Is(err, apperr.ErrNotFound) },
		},
		{
			name: "repository error",
			id:   "group-1",
			mockSetup: func(m *groupmock.MockGroupRepository) {
				m.EXPECT().GetByID(mock.Anything, "group-1").Return(&group.Group{
					Name: "Trip to Goa",
				}, nil)
				m.EXPECT().Delete(mock.Anything, "group-1").Return(errors.New("db error"))
			},
			wantErr:  true,
			errCheck: func(err error) bool { return err.Error() == "db error" },
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := groupmock.NewMockGroupRepository(t)
			tt.mockSetup(mockRepo)

			svc := group.NewService(mockRepo)
			err := svc.Delete(context.Background(), tt.id)

			if tt.wantErr {
				assert.Error(t, err)
				if tt.errCheck != nil {
					assert.True(t, tt.errCheck(err), "error check failed: %v", err)
				}
				return
			}

			assert.NoError(t, err)
		})
	}
}
