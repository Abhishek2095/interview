package group

import (
	"context"
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { db.Close() })

	gormDB, err := gorm.Open(mysql.New(mysql.Config{
		Conn:                      db,
		SkipInitializeWithVersion: true,
	}), &gorm.Config{})
	require.NoError(t, err)

	return gormDB, mock
}

func TestRepository_Create(t *testing.T) {
	tests := []struct {
		name      string
		group     *Group
		mockSetup func(sqlmock.Sqlmock)
		wantErr   bool
	}{
		{
			name: "success",
			group: &Group{
				Name: "Trip to Goa",
				Members: []GroupMember{
					{UserID: "user-1"},
				},
			},
			mockSetup: func(m sqlmock.Sqlmock) {
				m.ExpectBegin()
				m.ExpectExec(regexp.QuoteMeta("INSERT INTO `groups`")).
					WillReturnResult(sqlmock.NewResult(1, 1))
				m.ExpectExec(regexp.QuoteMeta("INSERT INTO `group_members`")).
					WillReturnResult(sqlmock.NewResult(1, 1))
				m.ExpectCommit()
			},
			wantErr: false,
		},
		{
			name: "error",
			group: &Group{
				Name: "Trip to Goa",
			},
			mockSetup: func(m sqlmock.Sqlmock) {
				m.ExpectBegin()
				m.ExpectExec(regexp.QuoteMeta("INSERT INTO `groups`")).
					WillReturnError(errors.New("db error"))
				m.ExpectRollback()
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := setupTestDB(t)
			tt.mockSetup(mock)

			repo := NewRepository(db)
			err := repo.Create(context.Background(), tt.group)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestRepository_GetByID(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name      string
		id        string
		mockSetup func(sqlmock.Sqlmock)
		wantErr   bool
		wantName  string
	}{
		{
			name: "success with preloaded members",
			id:   "group-1",
			mockSetup: func(m sqlmock.Sqlmock) {
				groupRows := sqlmock.NewRows([]string{"id", "created_at", "updated_at", "deleted_at", "name"}).
					AddRow("group-1", now, now, nil, "Trip to Goa")
				m.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `groups` WHERE id = ? AND `groups`.`deleted_at` IS NULL ORDER BY `groups`.`id` LIMIT ?")).
					WithArgs("group-1", 1).
					WillReturnRows(groupRows)

				memberRows := sqlmock.NewRows([]string{"id", "created_at", "updated_at", "deleted_at", "group_id", "user_id"}).
					AddRow("member-1", now, now, nil, "group-1", "user-1").
					AddRow("member-2", now, now, nil, "group-1", "user-2")
				m.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `group_members` WHERE `group_members`.`group_id` = ? AND `group_members`.`deleted_at` IS NULL")).
					WithArgs("group-1").
					WillReturnRows(memberRows)
			},
			wantErr:  false,
			wantName: "Trip to Goa",
		},
		{
			name: "not found",
			id:   "nonexistent",
			mockSetup: func(m sqlmock.Sqlmock) {
				m.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `groups` WHERE id = ? AND `groups`.`deleted_at` IS NULL ORDER BY `groups`.`id` LIMIT ?")).
					WithArgs("nonexistent", 1).
					WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at", "deleted_at", "name"}))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := setupTestDB(t)
			tt.mockSetup(mock)

			repo := NewRepository(db)
			got, err := repo.GetByID(context.Background(), tt.id)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, got)
			} else {
				assert.NoError(t, err)
				require.NotNil(t, got)
				assert.Equal(t, tt.wantName, got.Name)
				assert.Len(t, got.Members, 2)
				assert.Equal(t, "user-1", got.Members[0].UserID)
				assert.Equal(t, "user-2", got.Members[1].UserID)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestRepository_List(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name      string
		mockSetup func(sqlmock.Sqlmock)
		wantErr   bool
		wantLen   int
	}{
		{
			name: "success with members",
			mockSetup: func(m sqlmock.Sqlmock) {
				groupRows := sqlmock.NewRows([]string{"id", "created_at", "updated_at", "deleted_at", "name"}).
					AddRow("group-1", now, now, nil, "Group A").
					AddRow("group-2", now, now, nil, "Group B")
				m.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `groups` WHERE `groups`.`deleted_at` IS NULL")).
					WillReturnRows(groupRows)

				memberRows := sqlmock.NewRows([]string{"id", "created_at", "updated_at", "deleted_at", "group_id", "user_id"}).
					AddRow("member-1", now, now, nil, "group-1", "user-1").
					AddRow("member-2", now, now, nil, "group-2", "user-2")
				m.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `group_members` WHERE `group_members`.`group_id` IN (?,?) AND `group_members`.`deleted_at` IS NULL")).
					WithArgs("group-1", "group-2").
					WillReturnRows(memberRows)
			},
			wantErr: false,
			wantLen: 2,
		},
		{
			name: "empty list",
			mockSetup: func(m sqlmock.Sqlmock) {
				m.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `groups` WHERE `groups`.`deleted_at` IS NULL")).
					WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at", "deleted_at", "name"}))
			},
			wantErr: false,
			wantLen: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := setupTestDB(t)
			tt.mockSetup(mock)

			repo := NewRepository(db)
			got, err := repo.List(context.Background())

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Len(t, got, tt.wantLen)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestRepository_Update(t *testing.T) {
	tests := []struct {
		name      string
		group     *Group
		mockSetup func(sqlmock.Sqlmock)
		wantErr   bool
	}{
		{
			name: "success - deletes old members then saves",
			group: &Group{
				Name: "Updated Group",
				Members: []GroupMember{
					{UserID: "user-3"},
				},
			},
			mockSetup: func(m sqlmock.Sqlmock) {
				m.ExpectBegin()
				m.ExpectExec(regexp.QuoteMeta("UPDATE `group_members` SET `deleted_at`=? WHERE group_id = ? AND `group_members`.`deleted_at` IS NULL")).
					WithArgs(sqlmock.AnyArg(), "").
					WillReturnResult(sqlmock.NewResult(0, 1))
				m.ExpectExec(regexp.QuoteMeta("INSERT INTO `groups`")).
					WillReturnResult(sqlmock.NewResult(1, 1))
				m.ExpectExec(regexp.QuoteMeta("INSERT INTO `group_members`")).
					WillReturnResult(sqlmock.NewResult(1, 1))
				m.ExpectCommit()
			},
			wantErr: false,
		},
		{
			name: "error",
			group: &Group{
				Name: "Updated Group",
			},
			mockSetup: func(m sqlmock.Sqlmock) {
				m.ExpectBegin()
				m.ExpectExec(regexp.QuoteMeta("UPDATE `group_members` SET `deleted_at`=? WHERE group_id = ? AND `group_members`.`deleted_at` IS NULL")).
					WithArgs(sqlmock.AnyArg(), "").
					WillReturnError(errors.New("db error"))
				m.ExpectRollback()
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := setupTestDB(t)
			tt.mockSetup(mock)

			repo := NewRepository(db)
			err := repo.Update(context.Background(), tt.group)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestRepository_Delete(t *testing.T) {
	tests := []struct {
		name      string
		id        string
		mockSetup func(sqlmock.Sqlmock)
		wantErr   bool
	}{
		{
			name: "success - deletes members then group",
			id:   "group-1",
			mockSetup: func(m sqlmock.Sqlmock) {
				m.ExpectBegin()
				m.ExpectExec(regexp.QuoteMeta("UPDATE `group_members` SET `deleted_at`=? WHERE group_id = ? AND `group_members`.`deleted_at` IS NULL")).
					WithArgs(sqlmock.AnyArg(), "group-1").
					WillReturnResult(sqlmock.NewResult(0, 2))
				m.ExpectExec(regexp.QuoteMeta("UPDATE `groups` SET `deleted_at`=? WHERE id = ? AND `groups`.`deleted_at` IS NULL")).
					WithArgs(sqlmock.AnyArg(), "group-1").
					WillReturnResult(sqlmock.NewResult(0, 1))
				m.ExpectCommit()
			},
			wantErr: false,
		},
		{
			name: "error",
			id:   "group-1",
			mockSetup: func(m sqlmock.Sqlmock) {
				m.ExpectBegin()
				m.ExpectExec(regexp.QuoteMeta("UPDATE `group_members` SET `deleted_at`=? WHERE group_id = ? AND `group_members`.`deleted_at` IS NULL")).
					WithArgs(sqlmock.AnyArg(), "group-1").
					WillReturnError(errors.New("db error"))
				m.ExpectRollback()
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := setupTestDB(t)
			tt.mockSetup(mock)

			repo := NewRepository(db)
			err := repo.Delete(context.Background(), tt.id)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
