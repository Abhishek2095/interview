package user_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"

	"github.com/Abhishek2095/interview/internal/platform/apperr"
	"github.com/Abhishek2095/interview/internal/user"
	"github.com/Abhishek2095/interview/internal/user/usermock"
)

func TestServiceCreate(t *testing.T) {
	tests := []struct {
		name      string
		input     user.CreateInput
		mockSetup func(m *usermock.MockUserRepository)
		wantErr   error
		wantUser  bool
	}{
		{
			name:  "success",
			input: user.CreateInput{Name: "Alice", Email: "alice@example.com"},
			mockSetup: func(m *usermock.MockUserRepository) {
				m.EXPECT().Create(mock.Anything, mock.Anything).Return(nil)
			},
			wantUser: true,
		},
		{
			name:      "validation error - empty name",
			input:     user.CreateInput{Name: "", Email: "alice@example.com"},
			mockSetup: func(m *usermock.MockUserRepository) {},
			wantErr:   apperr.ErrValidation,
		},
		{
			name:      "validation error - bad email",
			input:     user.CreateInput{Name: "Alice", Email: "not-an-email"},
			mockSetup: func(m *usermock.MockUserRepository) {},
			wantErr:   apperr.ErrValidation,
		},
		{
			name:  "repository error",
			input: user.CreateInput{Name: "Alice", Email: "alice@example.com"},
			mockSetup: func(m *usermock.MockUserRepository) {
				m.EXPECT().Create(mock.Anything, mock.Anything).Return(errors.New("db connection failed"))
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := usermock.NewMockUserRepository(t)
			tt.mockSetup(mockRepo)

			svc := user.NewService(mockRepo)
			u, err := svc.Create(context.Background(), tt.input)

			if tt.name == "repository error" {
				assert.Error(t, err)
				assert.Nil(t, u)
				assert.Equal(t, "db connection failed", err.Error())
				return
			}

			if tt.wantErr != nil {
				assert.Error(t, err)
				assert.True(t, errors.Is(err, tt.wantErr), "expected error wrapping %v, got %v", tt.wantErr, err)
				assert.Nil(t, u)
				return
			}

			if tt.wantUser {
				assert.NoError(t, err)
				assert.NotNil(t, u)
				assert.Equal(t, tt.input.Name, u.Name)
				assert.Equal(t, tt.input.Email, u.Email)
			}
		})
	}
}

func TestServiceGetByID(t *testing.T) {
	existingUser := &user.User{Name: "Alice", Email: "alice@example.com"}

	tests := []struct {
		name      string
		id        string
		mockSetup func(m *usermock.MockUserRepository)
		wantErr   error
		wantUser  *user.User
	}{
		{
			name: "success",
			id:   "user-123",
			mockSetup: func(m *usermock.MockUserRepository) {
				m.EXPECT().GetByID(mock.Anything, "user-123").Return(existingUser, nil)
			},
			wantUser: existingUser,
		},
		{
			name: "not found",
			id:   "nonexistent",
			mockSetup: func(m *usermock.MockUserRepository) {
				m.EXPECT().GetByID(mock.Anything, "nonexistent").Return(nil, gorm.ErrRecordNotFound)
			},
			wantErr: apperr.ErrNotFound,
		},
		{
			name: "repository error",
			id:   "user-123",
			mockSetup: func(m *usermock.MockUserRepository) {
				m.EXPECT().GetByID(mock.Anything, "user-123").Return(nil, errors.New("db error"))
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := usermock.NewMockUserRepository(t)
			tt.mockSetup(mockRepo)

			svc := user.NewService(mockRepo)
			u, err := svc.GetByID(context.Background(), tt.id)

			if tt.name == "repository error" {
				assert.Error(t, err)
				assert.Nil(t, u)
				assert.Equal(t, "db error", err.Error())
				return
			}

			if tt.wantErr != nil {
				assert.Error(t, err)
				assert.True(t, errors.Is(err, tt.wantErr), "expected error wrapping %v, got %v", tt.wantErr, err)
				assert.Nil(t, u)
				return
			}

			assert.NoError(t, err)
			assert.Equal(t, tt.wantUser, u)
		})
	}
}

func TestServiceUpdate(t *testing.T) {
	tests := []struct {
		name      string
		id        string
		input     user.UpdateInput
		mockSetup func(m *usermock.MockUserRepository)
		wantErr   error
		wantName  string
		wantEmail string
	}{
		{
			name:  "success",
			id:    "user-123",
			input: user.UpdateInput{Name: "Bob", Email: "bob@example.com"},
			mockSetup: func(m *usermock.MockUserRepository) {
				u := &user.User{Name: "Alice", Email: "alice@example.com"}
				m.EXPECT().GetByID(mock.Anything, "user-123").Return(u, nil)
				m.EXPECT().Update(mock.Anything, mock.Anything).Return(nil)
			},
			wantName:  "Bob",
			wantEmail: "bob@example.com",
		},
		{
			name:  "not found",
			id:    "nonexistent",
			input: user.UpdateInput{Name: "Bob", Email: "bob@example.com"},
			mockSetup: func(m *usermock.MockUserRepository) {
				m.EXPECT().GetByID(mock.Anything, "nonexistent").Return(nil, gorm.ErrRecordNotFound)
			},
			wantErr: apperr.ErrNotFound,
		},
		{
			name:  "validation error - empty name",
			id:    "user-123",
			input: user.UpdateInput{Name: "", Email: "bob@example.com"},
			mockSetup: func(m *usermock.MockUserRepository) {
				m.EXPECT().GetByID(mock.Anything, "user-123").Return(&user.User{Name: "Alice", Email: "alice@example.com"}, nil)
			},
			wantErr: apperr.ErrValidation,
		},
		{
			name:  "repository error on save",
			id:    "user-123",
			input: user.UpdateInput{Name: "Bob", Email: "bob@example.com"},
			mockSetup: func(m *usermock.MockUserRepository) {
				u := &user.User{Name: "Alice", Email: "alice@example.com"}
				m.EXPECT().GetByID(mock.Anything, "user-123").Return(u, nil)
				m.EXPECT().Update(mock.Anything, mock.Anything).Return(errors.New("db write error"))
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := usermock.NewMockUserRepository(t)
			tt.mockSetup(mockRepo)

			svc := user.NewService(mockRepo)
			u, err := svc.Update(context.Background(), tt.id, tt.input)

			if tt.name == "repository error on save" {
				assert.Error(t, err)
				assert.Nil(t, u)
				assert.Equal(t, "db write error", err.Error())
				return
			}

			if tt.wantErr != nil {
				assert.Error(t, err)
				assert.True(t, errors.Is(err, tt.wantErr), "expected error wrapping %v, got %v", tt.wantErr, err)
				assert.Nil(t, u)
				return
			}

			assert.NoError(t, err)
			assert.NotNil(t, u)
			assert.Equal(t, tt.wantName, u.Name)
			assert.Equal(t, tt.wantEmail, u.Email)
		})
	}
}

func TestServiceDelete(t *testing.T) {
	tests := []struct {
		name      string
		id        string
		mockSetup func(m *usermock.MockUserRepository)
		wantErr   error
	}{
		{
			name: "success",
			id:   "user-123",
			mockSetup: func(m *usermock.MockUserRepository) {
				m.EXPECT().GetByID(mock.Anything, "user-123").Return(&user.User{Name: "Alice"}, nil)
				m.EXPECT().Delete(mock.Anything, "user-123").Return(nil)
			},
		},
		{
			name: "not found",
			id:   "nonexistent",
			mockSetup: func(m *usermock.MockUserRepository) {
				m.EXPECT().GetByID(mock.Anything, "nonexistent").Return(nil, gorm.ErrRecordNotFound)
			},
			wantErr: apperr.ErrNotFound,
		},
		{
			name: "repository error on GetByID",
			id:   "user-123",
			mockSetup: func(m *usermock.MockUserRepository) {
				m.EXPECT().GetByID(mock.Anything, "user-123").Return(nil, errors.New("db error"))
			},
		},
		{
			name: "repository error on Delete",
			id:   "user-123",
			mockSetup: func(m *usermock.MockUserRepository) {
				m.EXPECT().GetByID(mock.Anything, "user-123").Return(&user.User{Name: "Alice"}, nil)
				m.EXPECT().Delete(mock.Anything, "user-123").Return(errors.New("delete failed"))
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := usermock.NewMockUserRepository(t)
			tt.mockSetup(mockRepo)

			svc := user.NewService(mockRepo)
			err := svc.Delete(context.Background(), tt.id)

			if tt.wantErr != nil {
				assert.Error(t, err)
				assert.True(t, errors.Is(err, tt.wantErr), "expected error wrapping %v, got %v", tt.wantErr, err)
				return
			}

			switch tt.name {
			case "repository error on GetByID":
				assert.Error(t, err)
				assert.Equal(t, "db error", err.Error())
			case "repository error on Delete":
				assert.Error(t, err)
				assert.Equal(t, "delete failed", err.Error())
			default:
				assert.NoError(t, err)
			}
		})
	}
}
