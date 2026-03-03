package rolemap_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Abhishek2095/interview/internal/rolemap"
	"github.com/Abhishek2095/interview/pkg/logger/loggermock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// -------------------------------------------------------------------------
// mockRoleMapRepo – inline implementation of rolemap.RoleMapRepository
// -------------------------------------------------------------------------

type mockRoleMapRepo struct {
	// Assign
	assignCalledWith *rolemap.RoleMap
	assignErr        error
	assignCalled     bool

	// Revoke
	revokeCalledUserID uint
	revokeCalledRoleID uint
	revokeErr          error
	revokeCalled       bool

	// GetByUserID
	getByUserIDResult []rolemap.RoleMap
	getByUserIDErr    error

	// GetByRoleID
	getByRoleIDResult []rolemap.RoleMap
	getByRoleIDErr    error
}

func (m *mockRoleMapRepo) Assign(_ context.Context, rm *rolemap.RoleMap) error {
	m.assignCalled = true
	m.assignCalledWith = rm
	return m.assignErr
}

func (m *mockRoleMapRepo) Revoke(_ context.Context, userID, roleID uint) error {
	m.revokeCalled = true
	m.revokeCalledUserID = userID
	m.revokeCalledRoleID = roleID
	return m.revokeErr
}

func (m *mockRoleMapRepo) GetByUserID(_ context.Context, _ uint) ([]rolemap.RoleMap, error) {
	return m.getByUserIDResult, m.getByUserIDErr
}

func (m *mockRoleMapRepo) GetByRoleID(_ context.Context, _ uint) ([]rolemap.RoleMap, error) {
	return m.getByRoleIDResult, m.getByRoleIDErr
}

// -------------------------------------------------------------------------
// TestRoleMapService_Assign
// -------------------------------------------------------------------------

func TestRoleMapService_Assign(t *testing.T) {
	tests := []struct {
		name          string
		rm            *rolemap.RoleMap
		repoErr       error
		wantRepoCall  bool
		wantErr       bool
		wantErrSubstr string
	}{
		{
			name:         "valid RoleMap – calls repo",
			rm:           &rolemap.RoleMap{UserID: 1, RoleID: 2},
			wantRepoCall: true,
			wantErr:      false,
		},
		{
			name:          "missing UserID – validation error, repo not called",
			rm:            &rolemap.RoleMap{RoleID: 2},
			wantRepoCall:  false,
			wantErr:       true,
			wantErrSubstr: "UserID",
		},
		{
			name:          "missing RoleID – validation error, repo not called",
			rm:            &rolemap.RoleMap{UserID: 1},
			wantRepoCall:  false,
			wantErr:       true,
			wantErrSubstr: "RoleID",
		},
		{
			name:          "repo returns error",
			rm:            &rolemap.RoleMap{UserID: 1, RoleID: 2},
			repoErr:       errors.New("db failure"),
			wantRepoCall:  true,
			wantErr:       true,
			wantErrSubstr: "db failure",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockRoleMapRepo{assignErr: tt.repoErr}
			log := loggermock.NewMockLogger(t)
			svc := rolemap.NewRoleMapService(repo, log)

			err := svc.Assign(context.Background(), tt.rm)

			assert.Equal(t, tt.wantRepoCall, repo.assignCalled,
				"repo.Assign call expectation mismatch")

			if tt.wantErr {
				require.Error(t, err)
				if tt.wantErrSubstr != "" {
					assert.ErrorContains(t, err, tt.wantErrSubstr)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// -------------------------------------------------------------------------
// TestRoleMapService_Revoke
// -------------------------------------------------------------------------

func TestRoleMapService_Revoke(t *testing.T) {
	tests := []struct {
		name    string
		userID  uint
		roleID  uint
		repoErr error
		wantErr bool
	}{
		{
			name:    "success",
			userID:  1,
			roleID:  2,
			wantErr: false,
		},
		{
			name:    "repo error",
			userID:  1,
			roleID:  2,
			repoErr: errors.New("revoke failed"),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockRoleMapRepo{revokeErr: tt.repoErr}
			log := loggermock.NewMockLogger(t)
			svc := rolemap.NewRoleMapService(repo, log)

			err := svc.Revoke(context.Background(), tt.userID, tt.roleID)

			assert.True(t, repo.revokeCalled)
			assert.Equal(t, tt.userID, repo.revokeCalledUserID)
			assert.Equal(t, tt.roleID, repo.revokeCalledRoleID)

			if tt.wantErr {
				require.Error(t, err)
				assert.ErrorContains(t, err, tt.repoErr.Error())
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// -------------------------------------------------------------------------
// TestRoleMapService_GetByUserID
// -------------------------------------------------------------------------

func TestRoleMapService_GetByUserID(t *testing.T) {
	tests := []struct {
		name      string
		userID    uint
		repoData  []rolemap.RoleMap
		repoErr   error
		wantLen   int
		wantErr   bool
	}{
		{
			name:   "returns list",
			userID: 1,
			repoData: []rolemap.RoleMap{
				{UserID: 1, RoleID: 10},
				{UserID: 1, RoleID: 20},
			},
			wantLen: 2,
			wantErr: false,
		},
		{
			name:    "repo error",
			userID:  1,
			repoErr: errors.New("query error"),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockRoleMapRepo{
				getByUserIDResult: tt.repoData,
				getByUserIDErr:    tt.repoErr,
			}
			log := loggermock.NewMockLogger(t)
			svc := rolemap.NewRoleMapService(repo, log)

			result, err := svc.GetByUserID(context.Background(), tt.userID)

			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.Len(t, result, tt.wantLen)
			}
		})
	}
}

// -------------------------------------------------------------------------
// TestRoleMapService_GetByRoleID
// -------------------------------------------------------------------------

func TestRoleMapService_GetByRoleID(t *testing.T) {
	tests := []struct {
		name     string
		roleID   uint
		repoData []rolemap.RoleMap
		repoErr  error
		wantLen  int
		wantErr  bool
	}{
		{
			name:   "returns list",
			roleID: 10,
			repoData: []rolemap.RoleMap{
				{UserID: 100, RoleID: 10},
				{UserID: 200, RoleID: 10},
			},
			wantLen: 2,
			wantErr: false,
		},
		{
			name:    "repo error",
			roleID:  10,
			repoErr: errors.New("query error"),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockRoleMapRepo{
				getByRoleIDResult: tt.repoData,
				getByRoleIDErr:    tt.repoErr,
			}
			log := loggermock.NewMockLogger(t)
			svc := rolemap.NewRoleMapService(repo, log)

			result, err := svc.GetByRoleID(context.Background(), tt.roleID)

			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.Len(t, result, tt.wantLen)
			}
		})
	}
}
