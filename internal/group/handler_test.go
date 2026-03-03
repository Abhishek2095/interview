package group_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/Abhishek2095/interview/internal/group"
	"github.com/Abhishek2095/interview/internal/group/groupmock"
	"github.com/Abhishek2095/interview/internal/platform/apperr"
	"github.com/Abhishek2095/interview/pkg/logger/loggermock"
)

func TestHandler_Create(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		mockSetup  func(*groupmock.MockGroupService, *loggermock.MockLogger)
		wantStatus int
	}{
		{
			name: "success - 201",
			body: `{"name":"Trip to Goa","members":["user-1","user-2"]}`,
			mockSetup: func(ms *groupmock.MockGroupService, _ *loggermock.MockLogger) {
				ms.EXPECT().Create(mock.Anything, group.CreateInput{
					Name:    "Trip to Goa",
					Members: []string{"user-1", "user-2"},
				}).Return(&group.Group{
					Name: "Trip to Goa",
					Members: []group.GroupMember{
						{UserID: "user-1"},
						{UserID: "user-2"},
					},
				}, nil)
			},
			wantStatus: http.StatusCreated,
		},
		{
			name:       "bad JSON - 400",
			body:       `{invalid json}`,
			mockSetup:  func(_ *groupmock.MockGroupService, _ *loggermock.MockLogger) {},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "service validation error - 422",
			body: `{"name":"","members":["user-1"]}`,
			mockSetup: func(ms *groupmock.MockGroupService, _ *loggermock.MockLogger) {
				ms.EXPECT().Create(mock.Anything, group.CreateInput{
					Name:    "",
					Members: []string{"user-1"},
				}).Return(nil, apperr.NewValidation("name is required"))
			},
			wantStatus: http.StatusUnprocessableEntity,
		},
		{
			name: "service internal error - 500",
			body: `{"name":"Trip to Goa","members":["user-1"]}`,
			mockSetup: func(ms *groupmock.MockGroupService, ml *loggermock.MockLogger) {
				ms.EXPECT().Create(mock.Anything, group.CreateInput{
					Name:    "Trip to Goa",
					Members: []string{"user-1"},
				}).Return(nil, errors.New("db error"))
				ml.EXPECT().Error(mock.Anything, mock.Anything, mock.Anything).Return()
			},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSvc := groupmock.NewMockGroupService(t)
			mockLog := loggermock.NewMockLogger(t)
			tt.mockSetup(mockSvc, mockLog)

			h := group.NewHandler(mockSvc, mockLog)

			r := httptest.NewRequest(http.MethodPost, "/groups", bytes.NewBufferString(tt.body))
			r.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			h.Create(w, r)

			assert.Equal(t, tt.wantStatus, w.Code)
		})
	}
}

func TestHandler_List(t *testing.T) {
	tests := []struct {
		name       string
		mockSetup  func(*groupmock.MockGroupService, *loggermock.MockLogger)
		wantStatus int
	}{
		{
			name: "success - 200",
			mockSetup: func(ms *groupmock.MockGroupService, _ *loggermock.MockLogger) {
				ms.EXPECT().List(mock.Anything).Return([]group.Group{
					{Name: "Group A"},
					{Name: "Group B"},
				}, nil)
			},
			wantStatus: http.StatusOK,
		},
		{
			name: "service error - 500",
			mockSetup: func(ms *groupmock.MockGroupService, ml *loggermock.MockLogger) {
				ms.EXPECT().List(mock.Anything).Return(nil, errors.New("db error"))
				ml.EXPECT().Error(mock.Anything, mock.Anything, mock.Anything).Return()
			},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSvc := groupmock.NewMockGroupService(t)
			mockLog := loggermock.NewMockLogger(t)
			tt.mockSetup(mockSvc, mockLog)

			h := group.NewHandler(mockSvc, mockLog)

			r := httptest.NewRequest(http.MethodGet, "/groups", nil)
			w := httptest.NewRecorder()

			h.List(w, r)

			assert.Equal(t, tt.wantStatus, w.Code)
		})
	}
}

func TestHandler_Get(t *testing.T) {
	tests := []struct {
		name       string
		id         string
		mockSetup  func(*groupmock.MockGroupService, *loggermock.MockLogger)
		wantStatus int
	}{
		{
			name: "success - 200",
			id:   "group-1",
			mockSetup: func(ms *groupmock.MockGroupService, _ *loggermock.MockLogger) {
				ms.EXPECT().GetByID(mock.Anything, "group-1").Return(&group.Group{
					Name: "Trip to Goa",
				}, nil)
			},
			wantStatus: http.StatusOK,
		},
		{
			name: "not found - 404",
			id:   "nonexistent",
			mockSetup: func(ms *groupmock.MockGroupService, _ *loggermock.MockLogger) {
				ms.EXPECT().GetByID(mock.Anything, "nonexistent").Return(nil, apperr.NewNotFound("group"))
			},
			wantStatus: http.StatusNotFound,
		},
		{
			name: "internal error - 500",
			id:   "group-1",
			mockSetup: func(ms *groupmock.MockGroupService, ml *loggermock.MockLogger) {
				ms.EXPECT().GetByID(mock.Anything, "group-1").Return(nil, errors.New("db error"))
				ml.EXPECT().Error(mock.Anything, mock.Anything, mock.Anything).Return()
			},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSvc := groupmock.NewMockGroupService(t)
			mockLog := loggermock.NewMockLogger(t)
			tt.mockSetup(mockSvc, mockLog)

			h := group.NewHandler(mockSvc, mockLog)

			r := httptest.NewRequest(http.MethodGet, "/groups/"+tt.id, nil)
			r.SetPathValue("id", tt.id)
			w := httptest.NewRecorder()

			h.Get(w, r)

			assert.Equal(t, tt.wantStatus, w.Code)

			if tt.wantStatus == http.StatusOK {
				var resp map[string]interface{}
				err := json.NewDecoder(w.Body).Decode(&resp)
				assert.NoError(t, err)
				assert.Equal(t, "Trip to Goa", resp["name"])
			}
		})
	}
}

func TestHandler_Update(t *testing.T) {
	tests := []struct {
		name       string
		id         string
		body       string
		mockSetup  func(*groupmock.MockGroupService, *loggermock.MockLogger)
		wantStatus int
	}{
		{
			name: "success - 200",
			id:   "group-1",
			body: `{"name":"Updated Group","members":["user-3"]}`,
			mockSetup: func(ms *groupmock.MockGroupService, _ *loggermock.MockLogger) {
				ms.EXPECT().Update(mock.Anything, "group-1", group.UpdateInput{
					Name:    "Updated Group",
					Members: []string{"user-3"},
				}).Return(&group.Group{
					Name: "Updated Group",
					Members: []group.GroupMember{
						{UserID: "user-3"},
					},
				}, nil)
			},
			wantStatus: http.StatusOK,
		},
		{
			name:       "bad JSON - 400",
			id:         "group-1",
			body:       `{bad json`,
			mockSetup:  func(_ *groupmock.MockGroupService, _ *loggermock.MockLogger) {},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "not found - 404",
			id:   "nonexistent",
			body: `{"name":"Updated Group","members":["user-1"]}`,
			mockSetup: func(ms *groupmock.MockGroupService, _ *loggermock.MockLogger) {
				ms.EXPECT().Update(mock.Anything, "nonexistent", group.UpdateInput{
					Name:    "Updated Group",
					Members: []string{"user-1"},
				}).Return(nil, apperr.NewNotFound("group"))
			},
			wantStatus: http.StatusNotFound,
		},
		{
			name: "validation error - 422",
			id:   "group-1",
			body: `{"name":"","members":["user-1"]}`,
			mockSetup: func(ms *groupmock.MockGroupService, _ *loggermock.MockLogger) {
				ms.EXPECT().Update(mock.Anything, "group-1", group.UpdateInput{
					Name:    "",
					Members: []string{"user-1"},
				}).Return(nil, apperr.NewValidation("name is required"))
			},
			wantStatus: http.StatusUnprocessableEntity,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSvc := groupmock.NewMockGroupService(t)
			mockLog := loggermock.NewMockLogger(t)
			tt.mockSetup(mockSvc, mockLog)

			h := group.NewHandler(mockSvc, mockLog)

			r := httptest.NewRequest(http.MethodPut, "/groups/"+tt.id, bytes.NewBufferString(tt.body))
			r.Header.Set("Content-Type", "application/json")
			r.SetPathValue("id", tt.id)
			w := httptest.NewRecorder()

			h.Update(w, r)

			assert.Equal(t, tt.wantStatus, w.Code)
		})
	}
}

func TestHandler_Delete(t *testing.T) {
	tests := []struct {
		name       string
		id         string
		mockSetup  func(*groupmock.MockGroupService, *loggermock.MockLogger)
		wantStatus int
	}{
		{
			name: "success - 200",
			id:   "group-1",
			mockSetup: func(ms *groupmock.MockGroupService, _ *loggermock.MockLogger) {
				ms.EXPECT().Delete(mock.Anything, "group-1").Return(nil)
			},
			wantStatus: http.StatusOK,
		},
		{
			name: "not found - 404",
			id:   "nonexistent",
			mockSetup: func(ms *groupmock.MockGroupService, _ *loggermock.MockLogger) {
				ms.EXPECT().Delete(mock.Anything, "nonexistent").Return(apperr.NewNotFound("group"))
			},
			wantStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSvc := groupmock.NewMockGroupService(t)
			mockLog := loggermock.NewMockLogger(t)
			tt.mockSetup(mockSvc, mockLog)

			h := group.NewHandler(mockSvc, mockLog)

			r := httptest.NewRequest(http.MethodDelete, "/groups/"+tt.id, nil)
			r.SetPathValue("id", tt.id)
			w := httptest.NewRecorder()

			h.Delete(w, r)

			assert.Equal(t, tt.wantStatus, w.Code)

			if tt.wantStatus == http.StatusOK {
				var resp map[string]string
				err := json.NewDecoder(w.Body).Decode(&resp)
				assert.NoError(t, err)
				assert.Equal(t, "group deleted", resp["message"])
			}
		})
	}
}
