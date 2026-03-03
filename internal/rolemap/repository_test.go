package rolemap_test

import (
	"context"
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/Abhishek2095/interview/internal/rolemap"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// newTestDB creates a go-sqlmock backed *gorm.DB for repository tests.
func newTestDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock) {
	t.Helper()
	sqlDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { sqlDB.Close() })

	gormDB, err := gorm.Open(mysql.New(mysql.Config{
		Conn:                      sqlDB,
		SkipInitializeWithVersion: true,
	}), &gorm.Config{})
	require.NoError(t, err)
	return gormDB, mock
}

// -------------------------------------------------------------------------
// TestRoleMapRepository_Assign
// -------------------------------------------------------------------------

func TestRoleMapRepository_Assign(t *testing.T) {
	tests := []struct {
		name    string
		rm      *rolemap.RoleMap
		dbErr   error
		wantErr bool
	}{
		{
			name:    "success – creates row",
			rm:      &rolemap.RoleMap{UserID: 1, RoleID: 2},
			wantErr: false,
		},
		{
			name:    "db error",
			rm:      &rolemap.RoleMap{UserID: 3, RoleID: 4},
			dbErr:   errors.New("insert failed"),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := newTestDB(t)
			repo := rolemap.NewRoleMapRepository(db)

			// GORM issues an INSERT for Create.
			// Use a regex pattern that matches the INSERT regardless of column order
			// variations across GORM versions.
			insertSQL := `INSERT INTO .role_maps.`

			if tt.dbErr != nil {
				mock.ExpectBegin()
				mock.ExpectExec(insertSQL).
					WithArgs(
						sqlmock.AnyArg(), // created_at
						sqlmock.AnyArg(), // updated_at
						sqlmock.AnyArg(), // deleted_at
						tt.rm.UserID,
						tt.rm.RoleID,
					).WillReturnError(tt.dbErr)
				mock.ExpectRollback()
			} else {
				mock.ExpectBegin()
				mock.ExpectExec(insertSQL).
					WithArgs(
						sqlmock.AnyArg(),
						sqlmock.AnyArg(),
						sqlmock.AnyArg(),
						tt.rm.UserID,
						tt.rm.RoleID,
					).WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectCommit()
			}

			err := repo.Assign(context.Background(), tt.rm)

			if tt.wantErr {
				assert.Error(t, err)
				assert.ErrorContains(t, err, tt.dbErr.Error())
			} else {
				assert.NoError(t, err)
			}
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

// -------------------------------------------------------------------------
// TestRoleMapRepository_Revoke
// -------------------------------------------------------------------------

func TestRoleMapRepository_Revoke(t *testing.T) {
	tests := []struct {
		name    string
		userID  uint
		roleID  uint
		dbErr   error
		wantErr bool
	}{
		{
			name:    "success – soft deletes matching row",
			userID:  1,
			roleID:  2,
			wantErr: false,
		},
		{
			name:    "db error",
			userID:  5,
			roleID:  6,
			dbErr:   errors.New("delete failed"),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := newTestDB(t)
			repo := rolemap.NewRoleMapRepository(db)

			// GORM soft-delete emits an UPDATE … SET deleted_at=? WHERE … .
			// GORM wraps compound WHERE clauses in parentheses:
			// UPDATE `role_maps` SET `deleted_at`=? WHERE (user_id = ? AND role_id = ?) AND `role_maps`.`deleted_at` IS NULL
			deleteSQL := regexp.QuoteMeta(
				"UPDATE `role_maps` SET `deleted_at`=? WHERE (user_id = ? AND role_id = ?) AND `role_maps`.`deleted_at` IS NULL",
			)

			if tt.dbErr != nil {
				mock.ExpectBegin()
				mock.ExpectExec(deleteSQL).
					WithArgs(
						sqlmock.AnyArg(), // deleted_at timestamp
						tt.userID,
						tt.roleID,
					).WillReturnError(tt.dbErr)
				mock.ExpectRollback()
			} else {
				mock.ExpectBegin()
				mock.ExpectExec(deleteSQL).
					WithArgs(
						sqlmock.AnyArg(),
						tt.userID,
						tt.roleID,
					).WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectCommit()
			}

			err := repo.Revoke(context.Background(), tt.userID, tt.roleID)

			if tt.wantErr {
				assert.Error(t, err)
				assert.ErrorContains(t, err, tt.dbErr.Error())
			} else {
				assert.NoError(t, err)
			}
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

// -------------------------------------------------------------------------
// TestRoleMapRepository_GetByUserID
// -------------------------------------------------------------------------

func TestRoleMapRepository_GetByUserID(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name    string
		userID  uint
		rows    *sqlmock.Rows
		dbErr   error
		wantLen int
		wantErr bool
	}{
		{
			name:   "returns rows",
			userID: 1,
			rows: sqlmock.NewRows([]string{"id", "created_at", "updated_at", "deleted_at", "user_id", "role_id"}).
				AddRow(1, now, now, nil, 1, 10).
				AddRow(2, now, now, nil, 1, 20),
			wantLen: 2,
			wantErr: false,
		},
		{
			name:    "empty result set",
			userID:  99,
			rows:    sqlmock.NewRows([]string{"id", "created_at", "updated_at", "deleted_at", "user_id", "role_id"}),
			wantLen: 0,
			wantErr: false,
		},
		{
			name:    "db error",
			userID:  1,
			dbErr:   errors.New("query failed"),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := newTestDB(t)
			repo := rolemap.NewRoleMapRepository(db)

			selectSQL := regexp.QuoteMeta(
				"SELECT * FROM `role_maps` WHERE user_id = ? AND `role_maps`.`deleted_at` IS NULL",
			)

			if tt.dbErr != nil {
				mock.ExpectQuery(selectSQL).
					WithArgs(tt.userID).
					WillReturnError(tt.dbErr)
			} else {
				mock.ExpectQuery(selectSQL).
					WithArgs(tt.userID).
					WillReturnRows(tt.rows)
			}

			result, err := repo.GetByUserID(context.Background(), tt.userID)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.Len(t, result, tt.wantLen)
			}
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

// -------------------------------------------------------------------------
// TestRoleMapRepository_GetByRoleID
// -------------------------------------------------------------------------

func TestRoleMapRepository_GetByRoleID(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name    string
		roleID  uint
		rows    *sqlmock.Rows
		dbErr   error
		wantLen int
		wantErr bool
	}{
		{
			name:   "returns rows",
			roleID: 10,
			rows: sqlmock.NewRows([]string{"id", "created_at", "updated_at", "deleted_at", "user_id", "role_id"}).
				AddRow(1, now, now, nil, 100, 10).
				AddRow(2, now, now, nil, 200, 10),
			wantLen: 2,
			wantErr: false,
		},
		{
			name:    "empty result set",
			roleID:  99,
			rows:    sqlmock.NewRows([]string{"id", "created_at", "updated_at", "deleted_at", "user_id", "role_id"}),
			wantLen: 0,
			wantErr: false,
		},
		{
			name:    "db error",
			roleID:  10,
			dbErr:   errors.New("query failed"),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := newTestDB(t)
			repo := rolemap.NewRoleMapRepository(db)

			selectSQL := regexp.QuoteMeta(
				"SELECT * FROM `role_maps` WHERE role_id = ? AND `role_maps`.`deleted_at` IS NULL",
			)

			if tt.dbErr != nil {
				mock.ExpectQuery(selectSQL).
					WithArgs(tt.roleID).
					WillReturnError(tt.dbErr)
			} else {
				mock.ExpectQuery(selectSQL).
					WithArgs(tt.roleID).
					WillReturnRows(tt.rows)
			}

			result, err := repo.GetByRoleID(context.Background(), tt.roleID)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.Len(t, result, tt.wantLen)
			}
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
