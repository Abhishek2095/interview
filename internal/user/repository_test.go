package user

import (
	"context"
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/Abhishek2095/interview/internal/platform/model"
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

func TestRepositoryCreate(t *testing.T) {
	tests := []struct {
		name      string
		user      *User
		mockSetup func(m sqlmock.Sqlmock)
		wantErr   bool
	}{
		{
			name: "success",
			user: &User{Name: "Alice", Email: "alice@example.com"},
			mockSetup: func(m sqlmock.Sqlmock) {
				m.ExpectBegin()
				m.ExpectExec(regexp.QuoteMeta("INSERT INTO `users`")).
					WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
					WillReturnResult(sqlmock.NewResult(1, 1))
				m.ExpectCommit()
			},
			wantErr: false,
		},
		{
			name: "duplicate error",
			user: &User{Name: "Alice", Email: "alice@example.com"},
			mockSetup: func(m sqlmock.Sqlmock) {
				m.ExpectBegin()
				m.ExpectExec(regexp.QuoteMeta("INSERT INTO `users`")).
					WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
					WillReturnError(errors.New("Duplicate entry 'alice@example.com' for key 'email'"))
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
			err := repo.Create(context.Background(), tt.user)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestRepositoryGetByID(t *testing.T) {
	columns := []string{"id", "created_at", "updated_at", "deleted_at", "name", "email"}
	now := time.Now()

	tests := []struct {
		name      string
		id        string
		mockSetup func(m sqlmock.Sqlmock)
		wantErr   bool
		wantUser  *User
	}{
		{
			name: "success",
			id:   "user-123",
			mockSetup: func(m sqlmock.Sqlmock) {
				rows := sqlmock.NewRows(columns).
					AddRow("user-123", now, now, nil, "Alice", "alice@example.com")
				m.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `users` WHERE id = ? AND `users`.`deleted_at` IS NULL ORDER BY `users`.`id` LIMIT ?")).
					WithArgs("user-123", 1).
					WillReturnRows(rows)
			},
			wantErr: false,
			wantUser: &User{
				Name:  "Alice",
				Email: "alice@example.com",
			},
		},
		{
			name: "not found",
			id:   "nonexistent",
			mockSetup: func(m sqlmock.Sqlmock) {
				m.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `users` WHERE id = ? AND `users`.`deleted_at` IS NULL ORDER BY `users`.`id` LIMIT ?")).
					WithArgs("nonexistent", 1).
					WillReturnRows(sqlmock.NewRows(columns))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := setupTestDB(t)
			tt.mockSetup(mock)

			repo := NewRepository(db)
			u, err := repo.GetByID(context.Background(), tt.id)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, u)
				if tt.name == "not found" {
					assert.True(t, errors.Is(err, gorm.ErrRecordNotFound))
				}
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, u)
				assert.Equal(t, tt.wantUser.Name, u.Name)
				assert.Equal(t, tt.wantUser.Email, u.Email)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestRepositoryUpdate(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name      string
		user      *User
		mockSetup func(m sqlmock.Sqlmock)
		wantErr   bool
	}{
		{
			name: "success",
			user: &User{
				BaseModel: model.BaseModel{ID: "user-123"},
				Name:      "Bob",
				Email:     "bob@example.com",
			},
			mockSetup: func(m sqlmock.Sqlmock) {
				m.ExpectBegin()
				m.ExpectExec(regexp.QuoteMeta("UPDATE `users`")).
					WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), "user-123").
					WillReturnResult(sqlmock.NewResult(1, 1))
				m.ExpectCommit()
			},
			wantErr: false,
		},
		{
			name: "error",
			user: &User{
				BaseModel: model.BaseModel{ID: "user-456"},
				Name:      "Bob",
				Email:     "bob@example.com",
			},
			mockSetup: func(m sqlmock.Sqlmock) {
				m.ExpectBegin()
				m.ExpectExec(regexp.QuoteMeta("UPDATE `users`")).
					WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), "user-456").
					WillReturnError(errors.New("db write error"))
				m.ExpectRollback()
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := setupTestDB(t)

			// Pre-set timestamps so GORM doesn't generate unexpected values
			tt.user.CreatedAt = now
			tt.user.UpdatedAt = now
			tt.mockSetup(mock)

			repo := NewRepository(db)
			err := repo.Update(context.Background(), tt.user)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestRepositoryDelete(t *testing.T) {
	tests := []struct {
		name      string
		id        string
		mockSetup func(m sqlmock.Sqlmock)
		wantErr   bool
	}{
		{
			name: "success",
			id:   "user-123",
			mockSetup: func(m sqlmock.Sqlmock) {
				m.ExpectBegin()
				m.ExpectExec(regexp.QuoteMeta("UPDATE `users` SET `deleted_at`=? WHERE id = ? AND `users`.`deleted_at` IS NULL")).
					WithArgs(sqlmock.AnyArg(), "user-123").
					WillReturnResult(sqlmock.NewResult(0, 1))
				m.ExpectCommit()
			},
			wantErr: false,
		},
		{
			name: "error",
			id:   "user-123",
			mockSetup: func(m sqlmock.Sqlmock) {
				m.ExpectBegin()
				m.ExpectExec(regexp.QuoteMeta("UPDATE `users` SET `deleted_at`=? WHERE id = ? AND `users`.`deleted_at` IS NULL")).
					WithArgs(sqlmock.AnyArg(), "user-123").
					WillReturnError(errors.New("delete failed"))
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
