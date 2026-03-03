package user_test

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/Abhishek2095/interview/internal/platform/model"
	"github.com/Abhishek2095/interview/internal/user"
	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// newTestDB returns a GORM *gorm.DB backed by a go-sqlmock connection and the
// corresponding sqlmock.Sqlmock controller.  The underlying *sql.DB is closed
// automatically when the test ends.
func newTestDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock) {
	t.Helper()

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

// ---------------------------------------------------------------------------
// TestUserRepository_Create
// ---------------------------------------------------------------------------

func TestUserRepository_Create(t *testing.T) {
	tests := []struct {
		name    string
		user    *user.User
		setup   func(mock sqlmock.Sqlmock)
		wantErr bool
	}{
		{
			name: "success",
			user: &user.User{Name: "Alice", TenantID: 1},
			setup: func(m sqlmock.Sqlmock) {
				m.ExpectBegin()
				m.ExpectExec(regexp.QuoteMeta("INSERT INTO")).
					WillReturnResult(sqlmock.NewResult(1, 1))
				m.ExpectCommit()
			},
			wantErr: false,
		},
		{
			name: "db error",
			user: &user.User{Name: "Bob", TenantID: 2},
			setup: func(m sqlmock.Sqlmock) {
				m.ExpectBegin()
				m.ExpectExec(regexp.QuoteMeta("INSERT INTO")).
					WillReturnError(errors.New("insert failed"))
				m.ExpectRollback()
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gormDB, mock := newTestDB(t)
			tt.setup(mock)

			repo := user.NewUserRepository(gormDB)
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

// ---------------------------------------------------------------------------
// TestUserRepository_GetByID
// ---------------------------------------------------------------------------

func TestUserRepository_GetByID(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name    string
		id      uint
		setup   func(mock sqlmock.Sqlmock)
		wantErr bool
		wantNil bool
	}{
		{
			name: "found",
			id:   1,
			setup: func(m sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"id", "created_at", "updated_at", "deleted_at", "name", "tenant_id"}).
					AddRow(1, now, now, nil, "Alice", 10)
				m.ExpectQuery("SELECT").
					WillReturnRows(rows)
			},
			wantErr: false,
			wantNil: false,
		},
		{
			name: "not found",
			id:   99,
			setup: func(m sqlmock.Sqlmock) {
				m.ExpectQuery("SELECT").
					WillReturnError(gorm.ErrRecordNotFound)
			},
			wantErr: true,
			wantNil: true,
		},
		{
			name: "db error",
			id:   2,
			setup: func(m sqlmock.Sqlmock) {
				m.ExpectQuery("SELECT").
					WillReturnError(errors.New("connection reset"))
			},
			wantErr: true,
			wantNil: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gormDB, mock := newTestDB(t)
			tt.setup(mock)

			repo := user.NewUserRepository(gormDB)
			got, err := repo.GetByID(context.Background(), tt.id)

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
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

// ---------------------------------------------------------------------------
// TestUserRepository_GetByTenantID
// ---------------------------------------------------------------------------

func TestUserRepository_GetByTenantID(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name     string
		tenantID uint
		setup    func(mock sqlmock.Sqlmock)
		wantLen  int
		wantErr  bool
	}{
		{
			name:     "returns rows",
			tenantID: 5,
			setup: func(m sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"id", "created_at", "updated_at", "deleted_at", "name", "tenant_id"}).
					AddRow(1, now, now, nil, "Alice", 5).
					AddRow(2, now, now, nil, "Bob", 5)
				m.ExpectQuery("SELECT").
					WillReturnRows(rows)
			},
			wantLen: 2,
			wantErr: false,
		},
		{
			name:     "empty result",
			tenantID: 99,
			setup: func(m sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"id", "created_at", "updated_at", "deleted_at", "name", "tenant_id"})
				m.ExpectQuery("SELECT").
					WillReturnRows(rows)
			},
			wantLen: 0,
			wantErr: false,
		},
		{
			name:     "db error",
			tenantID: 1,
			setup: func(m sqlmock.Sqlmock) {
				m.ExpectQuery("SELECT").
					WillReturnError(errors.New("timeout"))
			},
			wantLen: 0,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gormDB, mock := newTestDB(t)
			tt.setup(mock)

			repo := user.NewUserRepository(gormDB)
			got, err := repo.GetByTenantID(context.Background(), tt.tenantID)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, got)
			} else {
				assert.NoError(t, err)
				assert.Len(t, got, tt.wantLen)
			}
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

// ---------------------------------------------------------------------------
// TestUserRepository_Update
// ---------------------------------------------------------------------------

func TestUserRepository_Update(t *testing.T) {
	tests := []struct {
		name    string
		user    *user.User
		setup   func(mock sqlmock.Sqlmock)
		wantErr bool
	}{
		{
			// ID must be non-zero so GORM's Save issues UPDATE rather than INSERT.
			name: "success",
			user: &user.User{BaseModel: model.BaseModel{ID: 1}, Name: "Alice Updated", TenantID: 1},
			setup: func(m sqlmock.Sqlmock) {
				m.ExpectBegin()
				m.ExpectExec("UPDATE").
					WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
					WillReturnResult(sqlmock.NewResult(1, 1))
				m.ExpectCommit()
			},
			wantErr: false,
		},
		{
			name: "db error",
			user: &user.User{BaseModel: model.BaseModel{ID: 2}, Name: "Bob", TenantID: 2},
			setup: func(m sqlmock.Sqlmock) {
				m.ExpectBegin()
				m.ExpectExec("UPDATE").
					WillReturnError(errors.New("update failed"))
				m.ExpectRollback()
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gormDB, mock := newTestDB(t)
			tt.setup(mock)

			repo := user.NewUserRepository(gormDB)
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

// ---------------------------------------------------------------------------
// TestUserRepository_Delete
// ---------------------------------------------------------------------------

func TestUserRepository_Delete(t *testing.T) {
	tests := []struct {
		name    string
		id      uint
		setup   func(mock sqlmock.Sqlmock)
		wantErr bool
	}{
		{
			// GORM soft-delete issues an UPDATE setting deleted_at rather than
			// a hard DELETE statement.
			name: "success (soft delete)",
			id:   1,
			setup: func(m sqlmock.Sqlmock) {
				m.ExpectBegin()
				m.ExpectExec("UPDATE").
					WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg()).
					WillReturnResult(sqlmock.NewResult(0, 1))
				m.ExpectCommit()
			},
			wantErr: false,
		},
		{
			name: "db error",
			id:   2,
			setup: func(m sqlmock.Sqlmock) {
				m.ExpectBegin()
				m.ExpectExec("UPDATE").
					WillReturnError(errors.New("delete failed"))
				m.ExpectRollback()
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gormDB, mock := newTestDB(t)
			tt.setup(mock)

			repo := user.NewUserRepository(gormDB)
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

// ---------------------------------------------------------------------------
// TestUserRepository_List
// ---------------------------------------------------------------------------

func TestUserRepository_List(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name    string
		setup   func(mock sqlmock.Sqlmock)
		wantLen int
		wantErr bool
	}{
		{
			name: "returns rows",
			setup: func(m sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"id", "created_at", "updated_at", "deleted_at", "name", "tenant_id"}).
					AddRow(1, now, now, nil, "Alice", 1).
					AddRow(2, now, now, nil, "Bob", 2).
					AddRow(3, now, now, sql.NullTime{}, "Carol", 3)
				m.ExpectQuery("SELECT").
					WillReturnRows(rows)
			},
			wantLen: 3,
			wantErr: false,
		},
		{
			name: "empty result",
			setup: func(m sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"id", "created_at", "updated_at", "deleted_at", "name", "tenant_id"})
				m.ExpectQuery("SELECT").
					WillReturnRows(rows)
			},
			wantLen: 0,
			wantErr: false,
		},
		{
			name: "db error",
			setup: func(m sqlmock.Sqlmock) {
				m.ExpectQuery("SELECT").
					WillReturnError(errors.New("query failed"))
			},
			wantLen: 0,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gormDB, mock := newTestDB(t)
			tt.setup(mock)

			repo := user.NewUserRepository(gormDB)
			got, err := repo.List(context.Background())

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, got)
			} else {
				assert.NoError(t, err)
				assert.Len(t, got, tt.wantLen)
			}
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
