package tenant_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Abhishek2095/interview/internal/platform/model"
	"github.com/Abhishek2095/interview/internal/tenant"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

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

func TestTenantRepository_Create(t *testing.T) {
	tests := []struct {
		name    string
		tenant  *tenant.Tenant
		setup   func(m sqlmock.Sqlmock)
		wantErr bool
	}{
		{
			name:   "success - row inserted",
			tenant: &tenant.Tenant{Name: "Acme Corp"},
			setup: func(m sqlmock.Sqlmock) {
				m.ExpectBegin()
				m.ExpectExec("INSERT INTO").
					WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
					WillReturnResult(sqlmock.NewResult(1, 1))
				m.ExpectCommit()
			},
			wantErr: false,
		},
		{
			name:   "db error",
			tenant: &tenant.Tenant{Name: "Acme Corp"},
			setup: func(m sqlmock.Sqlmock) {
				m.ExpectBegin()
				m.ExpectExec("INSERT INTO").
					WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
					WillReturnError(errors.New("db connection error"))
				m.ExpectRollback()
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gormDB, mock := newTestDB(t)
			tt.setup(mock)

			repo := tenant.NewTenantRepository(gormDB)
			err := repo.Create(context.Background(), tt.tenant)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestTenantRepository_GetByID(t *testing.T) {
	columns := []string{"id", "created_at", "updated_at", "deleted_at", "name"}
	now := time.Now()

	tests := []struct {
		name    string
		id      uint
		setup   func(m sqlmock.Sqlmock)
		wantErr bool
		errIs   error
	}{
		{
			name: "found",
			id:   1,
			setup: func(m sqlmock.Sqlmock) {
				rows := sqlmock.NewRows(columns).
					AddRow(1, now, now, nil, "Acme Corp")
				m.ExpectQuery("SELECT").
					WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg()).
					WillReturnRows(rows)
			},
			wantErr: false,
		},
		{
			name: "not found",
			id:   99,
			setup: func(m sqlmock.Sqlmock) {
				m.ExpectQuery("SELECT").
					WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg()).
					WillReturnError(gorm.ErrRecordNotFound)
			},
			wantErr: true,
			errIs:   gorm.ErrRecordNotFound,
		},
		{
			name: "db error",
			id:   1,
			setup: func(m sqlmock.Sqlmock) {
				m.ExpectQuery("SELECT").
					WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg()).
					WillReturnError(errors.New("connection timeout"))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gormDB, mock := newTestDB(t)
			tt.setup(mock)

			repo := tenant.NewTenantRepository(gormDB)
			result, err := repo.GetByID(context.Background(), tt.id)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, result)
				if tt.errIs != nil {
					assert.ErrorIs(t, err, tt.errIs)
				}
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, tt.id, result.ID)
			}
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestTenantRepository_Update(t *testing.T) {
	// GORM's Save() issues an UPDATE only when the primary key is non-zero.
	tenantWithID := func(name string) *tenant.Tenant {
		return &tenant.Tenant{
			BaseModel: model.BaseModel{ID: 1},
			Name:      name,
		}
	}

	tests := []struct {
		name    string
		tenant  *tenant.Tenant
		setup   func(m sqlmock.Sqlmock)
		wantErr bool
	}{
		{
			name:   "success",
			tenant: tenantWithID("Updated Corp"),
			setup: func(m sqlmock.Sqlmock) {
				m.ExpectBegin()
				m.ExpectExec("UPDATE").
					WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
					WillReturnResult(sqlmock.NewResult(1, 1))
				m.ExpectCommit()
			},
			wantErr: false,
		},
		{
			name:   "db error",
			tenant: tenantWithID("Updated Corp"),
			setup: func(m sqlmock.Sqlmock) {
				m.ExpectBegin()
				m.ExpectExec("UPDATE").
					WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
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

			repo := tenant.NewTenantRepository(gormDB)
			err := repo.Update(context.Background(), tt.tenant)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestTenantRepository_Delete(t *testing.T) {
	tests := []struct {
		name    string
		id      uint
		setup   func(m sqlmock.Sqlmock)
		wantErr bool
	}{
		{
			// GORM soft delete issues an UPDATE setting deleted_at, not a DELETE statement.
			name: "success - soft delete updates deleted_at",
			id:   1,
			setup: func(m sqlmock.Sqlmock) {
				m.ExpectBegin()
				m.ExpectExec("UPDATE").
					WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg()).
					WillReturnResult(sqlmock.NewResult(1, 1))
				m.ExpectCommit()
			},
			wantErr: false,
		},
		{
			name: "db error",
			id:   1,
			setup: func(m sqlmock.Sqlmock) {
				m.ExpectBegin()
				m.ExpectExec("UPDATE").
					WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg()).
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

			repo := tenant.NewTenantRepository(gormDB)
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

func TestTenantRepository_List(t *testing.T) {
	columns := []string{"id", "created_at", "updated_at", "deleted_at", "name"}
	now := time.Now()

	tests := []struct {
		name      string
		setup     func(m sqlmock.Sqlmock)
		wantErr   bool
		wantCount int
	}{
		{
			name: "returns rows",
			setup: func(m sqlmock.Sqlmock) {
				rows := sqlmock.NewRows(columns).
					AddRow(1, now, now, nil, "Tenant A").
					AddRow(2, now, now, nil, "Tenant B")
				m.ExpectQuery("SELECT").
					WillReturnRows(rows)
			},
			wantErr:   false,
			wantCount: 2,
		},
		{
			name: "empty table",
			setup: func(m sqlmock.Sqlmock) {
				rows := sqlmock.NewRows(columns)
				m.ExpectQuery("SELECT").
					WillReturnRows(rows)
			},
			wantErr:   false,
			wantCount: 0,
		},
		{
			name: "db error",
			setup: func(m sqlmock.Sqlmock) {
				m.ExpectQuery("SELECT").
					WillReturnError(errors.New("query failed"))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gormDB, mock := newTestDB(t)
			tt.setup(mock)

			repo := tenant.NewTenantRepository(gormDB)
			results, err := repo.List(context.Background())

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, results)
			} else {
				assert.NoError(t, err)
				assert.Len(t, results, tt.wantCount)
			}
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
