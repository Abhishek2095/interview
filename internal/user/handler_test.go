package user_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/Abhishek2095/interview/internal/platform/apperr"
	"github.com/Abhishek2095/interview/internal/user"
	"github.com/Abhishek2095/interview/internal/user/usermock"
	"github.com/Abhishek2095/interview/pkg/logger/loggermock"
)

func TestHandlerCreate(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		mockSetup  func(svc *usermock.MockUserService, log *loggermock.MockLogger)
		wantStatus int
	}{
		{
			name: "success - 201",
			body: `{"name":"Alice","email":"alice@example.com"}`,
			mockSetup: func(svc *usermock.MockUserService, log *loggermock.MockLogger) {
				svc.EXPECT().Create(mock.Anything, user.CreateInput{Name: "Alice", Email: "alice@example.com"}).
					Return(&user.User{Name: "Alice", Email: "alice@example.com"}, nil)
			},
			wantStatus: http.StatusCreated,
		},
		{
			name: "bad JSON - 400",
			body: `{invalid json`,
			mockSetup: func(svc *usermock.MockUserService, log *loggermock.MockLogger) {
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "service validation error - 422",
			body: `{"name":"Alice","email":"alice@example.com"}`,
			mockSetup: func(svc *usermock.MockUserService, log *loggermock.MockLogger) {
				svc.EXPECT().Create(mock.Anything, user.CreateInput{Name: "Alice", Email: "alice@example.com"}).
					Return(nil, apperr.NewValidation("name is required"))
			},
			wantStatus: http.StatusUnprocessableEntity,
		},
		{
			name: "service internal error - 500",
			body: `{"name":"Alice","email":"alice@example.com"}`,
			mockSetup: func(svc *usermock.MockUserService, log *loggermock.MockLogger) {
				svc.EXPECT().Create(mock.Anything, user.CreateInput{Name: "Alice", Email: "alice@example.com"}).
					Return(nil, errors.New("unexpected failure"))
				log.EXPECT().Error(mock.Anything, mock.Anything, mock.Anything).Return()
			},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSvc := usermock.NewMockUserService(t)
			mockLog := loggermock.NewMockLogger(t)
			tt.mockSetup(mockSvc, mockLog)

			h := user.NewHandler(mockSvc, mockLog)

			r := httptest.NewRequest(http.MethodPost, "/users", bytes.NewBufferString(tt.body))
			r.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			h.Create(w, r)

			assert.Equal(t, tt.wantStatus, w.Code)
		})
	}
}

func TestHandlerGet(t *testing.T) {
	tests := []struct {
		name       string
		id         string
		mockSetup  func(svc *usermock.MockUserService, log *loggermock.MockLogger)
		wantStatus int
	}{
		{
			name: "success - 200",
			id:   "user-123",
			mockSetup: func(svc *usermock.MockUserService, log *loggermock.MockLogger) {
				svc.EXPECT().GetByID(mock.Anything, "user-123").
					Return(&user.User{Name: "Alice", Email: "alice@example.com"}, nil)
			},
			wantStatus: http.StatusOK,
		},
		{
			name: "not found - 404",
			id:   "nonexistent",
			mockSetup: func(svc *usermock.MockUserService, log *loggermock.MockLogger) {
				svc.EXPECT().GetByID(mock.Anything, "nonexistent").
					Return(nil, apperr.NewNotFound("user"))
			},
			wantStatus: http.StatusNotFound,
		},
		{
			name: "internal error - 500",
			id:   "user-123",
			mockSetup: func(svc *usermock.MockUserService, log *loggermock.MockLogger) {
				svc.EXPECT().GetByID(mock.Anything, "user-123").
					Return(nil, errors.New("db failure"))
				log.EXPECT().Error(mock.Anything, mock.Anything, mock.Anything).Return()
			},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSvc := usermock.NewMockUserService(t)
			mockLog := loggermock.NewMockLogger(t)
			tt.mockSetup(mockSvc, mockLog)

			h := user.NewHandler(mockSvc, mockLog)

			r := httptest.NewRequest(http.MethodGet, "/users/"+tt.id, nil)
			r.SetPathValue("id", tt.id)
			w := httptest.NewRecorder()

			h.Get(w, r)

			assert.Equal(t, tt.wantStatus, w.Code)

			if tt.wantStatus == http.StatusOK {
				var resp user.User
				err := json.NewDecoder(w.Body).Decode(&resp)
				assert.NoError(t, err)
				assert.Equal(t, "Alice", resp.Name)
			}
		})
	}
}

func TestHandlerUpdate(t *testing.T) {
	tests := []struct {
		name       string
		id         string
		body       string
		mockSetup  func(svc *usermock.MockUserService, log *loggermock.MockLogger)
		wantStatus int
	}{
		{
			name: "success - 200",
			id:   "user-123",
			body: `{"name":"Bob","email":"bob@example.com"}`,
			mockSetup: func(svc *usermock.MockUserService, log *loggermock.MockLogger) {
				svc.EXPECT().Update(mock.Anything, "user-123", user.UpdateInput{Name: "Bob", Email: "bob@example.com"}).
					Return(&user.User{Name: "Bob", Email: "bob@example.com"}, nil)
			},
			wantStatus: http.StatusOK,
		},
		{
			name: "bad JSON - 400",
			id:   "user-123",
			body: `{broken`,
			mockSetup: func(svc *usermock.MockUserService, log *loggermock.MockLogger) {
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "not found - 404",
			id:   "nonexistent",
			body: `{"name":"Bob","email":"bob@example.com"}`,
			mockSetup: func(svc *usermock.MockUserService, log *loggermock.MockLogger) {
				svc.EXPECT().Update(mock.Anything, "nonexistent", user.UpdateInput{Name: "Bob", Email: "bob@example.com"}).
					Return(nil, apperr.NewNotFound("user"))
			},
			wantStatus: http.StatusNotFound,
		},
		{
			name: "validation error - 422",
			id:   "user-123",
			body: `{"name":"Bob","email":"bob@example.com"}`,
			mockSetup: func(svc *usermock.MockUserService, log *loggermock.MockLogger) {
				svc.EXPECT().Update(mock.Anything, "user-123", user.UpdateInput{Name: "Bob", Email: "bob@example.com"}).
					Return(nil, apperr.NewValidation("invalid input"))
			},
			wantStatus: http.StatusUnprocessableEntity,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSvc := usermock.NewMockUserService(t)
			mockLog := loggermock.NewMockLogger(t)
			tt.mockSetup(mockSvc, mockLog)

			h := user.NewHandler(mockSvc, mockLog)

			r := httptest.NewRequest(http.MethodPut, "/users/"+tt.id, bytes.NewBufferString(tt.body))
			r.Header.Set("Content-Type", "application/json")
			r.SetPathValue("id", tt.id)
			w := httptest.NewRecorder()

			h.Update(w, r)

			assert.Equal(t, tt.wantStatus, w.Code)
		})
	}
}

func TestHandlerDelete(t *testing.T) {
	tests := []struct {
		name       string
		id         string
		mockSetup  func(svc *usermock.MockUserService, log *loggermock.MockLogger)
		wantStatus int
	}{
		{
			name: "success - 200",
			id:   "user-123",
			mockSetup: func(svc *usermock.MockUserService, log *loggermock.MockLogger) {
				svc.EXPECT().Delete(mock.Anything, "user-123").Return(nil)
			},
			wantStatus: http.StatusOK,
		},
		{
			name: "not found - 404",
			id:   "nonexistent",
			mockSetup: func(svc *usermock.MockUserService, log *loggermock.MockLogger) {
				svc.EXPECT().Delete(mock.Anything, "nonexistent").Return(apperr.NewNotFound("user"))
			},
			wantStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSvc := usermock.NewMockUserService(t)
			mockLog := loggermock.NewMockLogger(t)
			tt.mockSetup(mockSvc, mockLog)

			h := user.NewHandler(mockSvc, mockLog)

			r := httptest.NewRequest(http.MethodDelete, "/users/"+tt.id, nil)
			r.SetPathValue("id", tt.id)
			w := httptest.NewRecorder()

			h.Delete(w, r)

			assert.Equal(t, tt.wantStatus, w.Code)

			if tt.wantStatus == http.StatusOK {
				var resp map[string]string
				err := json.NewDecoder(w.Body).Decode(&resp)
				assert.NoError(t, err)
				assert.Equal(t, "user deleted", resp["message"])
			}
		})
	}
}
