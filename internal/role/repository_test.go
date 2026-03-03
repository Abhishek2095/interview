package role_test

import (
	"context"
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/Abhishek2095/interview/internal/role"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// newTestDB creates a go-sqlmock backed *gorm.DB suitable for repository tests.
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

// roleColumns are the column names returned by SELECT queries on the roles table.
var roleColumns = []string{"id", "created_at", "updated_at", "deleted_at", "name", "tenant_id"}

// accessColumns are the column names returned by SELECT queries on the role_accesses table.
var accessColumns = []string{"id", "created_at", "updated_at", "deleted_at", "role_id", "access_id", "access_type"}

func now() time.Time { return time.Now() }

// ---------------------------------------------------------------------------
// TestRoleRepository_Create
// ---------------------------------------------------------------------------

func TestRoleRepository_Create(t *testing.T) {
	tests := []struct {
		name    string
		role    *role.Role
		setup   func(m sqlmock.Sqlmock)
		wantErr bool
	}{
		{
			name: "success",
			role: &role.Role{Name: "admin", TenantID: 1},
			setup: func(m sqlmock.Sqlmock) {
				m.ExpectBegin()
				m.ExpectExec(regexp.QuoteMeta("INSERT INTO `roles`")).
					WithArgs(
						sqlmock.AnyArg(), // created_at
						sqlmock.AnyArg(), // updated_at
						sqlmock.AnyArg(), // deleted_at
						"admin",
						uint(1),
					).
					WillReturnResult(sqlmock.NewResult(1, 1))
				m.ExpectCommit()
			},
			wantErr: false,
		},
		{
			name: "db error",
			role: &role.Role{Name: "admin", TenantID: 1},
			setup: func(m sqlmock.Sqlmock) {
				m.ExpectBegin()
				m.ExpectExec(regexp.QuoteMeta("INSERT INTO `roles`")).
					WithArgs(
						sqlmock.AnyArg(),
						sqlmock.AnyArg(),
						sqlmock.AnyArg(),
						"admin",
						uint(1),
					).
					WillReturnError(errors.New("db error"))
				m.ExpectRollback()
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := newTestDB(t)
			tt.setup(mock)
			repo := role.NewRoleRepository(db)

			err := repo.Create(context.Background(), tt.role)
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
// TestRoleRepository_GetByID
// ---------------------------------------------------------------------------

func TestRoleRepository_GetByID(t *testing.T) {
	ts := now()

	tests := []struct {
		name    string
		id      uint
		setup   func(m sqlmock.Sqlmock)
		wantErr bool
		wantNil bool
	}{
		{
			name: "found",
			id:   1,
			setup: func(m sqlmock.Sqlmock) {
				rows := sqlmock.NewRows(roleColumns).
					AddRow(1, ts, ts, nil, "admin", uint(1))
				m.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `roles`")).
					WithArgs(uint(1), 1).
					WillReturnRows(rows)
			},
			wantErr: false,
			wantNil: false,
		},
		{
			name: "not found",
			id:   99,
			setup: func(m sqlmock.Sqlmock) {
				rows := sqlmock.NewRows(roleColumns)
				m.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `roles`")).
					WithArgs(uint(99), 1).
					WillReturnRows(rows)
			},
			wantErr: true,
			wantNil: true,
		},
		{
			name: "db error",
			id:   1,
			setup: func(m sqlmock.Sqlmock) {
				m.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `roles`")).
					WithArgs(uint(1), 1).
					WillReturnError(errors.New("connection error"))
			},
			wantErr: true,
			wantNil: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := newTestDB(t)
			tt.setup(mock)
			repo := role.NewRoleRepository(db)

			got, err := repo.GetByID(context.Background(), tt.id)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			if tt.wantNil {
				assert.Nil(t, got)
			} else {
				require.NotNil(t, got)
				assert.Equal(t, tt.id, got.ID)
			}
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

// ---------------------------------------------------------------------------
// TestRoleRepository_GetByTenantID
// ---------------------------------------------------------------------------

func TestRoleRepository_GetByTenantID(t *testing.T) {
	ts := now()

	tests := []struct {
		name      string
		tenantID  uint
		setup     func(m sqlmock.Sqlmock)
		wantErr   bool
		wantCount int
	}{
		{
			name:     "rows returned",
			tenantID: 1,
			setup: func(m sqlmock.Sqlmock) {
				rows := sqlmock.NewRows(roleColumns).
					AddRow(1, ts, ts, nil, "admin", uint(1)).
					AddRow(2, ts, ts, nil, "viewer", uint(1))
				m.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `roles` WHERE tenant_id = ?")).
					WithArgs(uint(1)).
					WillReturnRows(rows)
			},
			wantErr:   false,
			wantCount: 2,
		},
		{
			name:     "empty result",
			tenantID: 2,
			setup: func(m sqlmock.Sqlmock) {
				rows := sqlmock.NewRows(roleColumns)
				m.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `roles` WHERE tenant_id = ?")).
					WithArgs(uint(2)).
					WillReturnRows(rows)
			},
			wantErr:   false,
			wantCount: 0,
		},
		{
			name:     "db error",
			tenantID: 1,
			setup: func(m sqlmock.Sqlmock) {
				m.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `roles` WHERE tenant_id = ?")).
					WithArgs(uint(1)).
					WillReturnError(errors.New("db error"))
			},
			wantErr:   true,
			wantCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := newTestDB(t)
			tt.setup(mock)
			repo := role.NewRoleRepository(db)

			got, err := repo.GetByTenantID(context.Background(), tt.tenantID)
			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, got)
			} else {
				assert.NoError(t, err)
				assert.Len(t, got, tt.wantCount)
			}
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

// ---------------------------------------------------------------------------
// TestRoleRepository_Update
// ---------------------------------------------------------------------------

func TestRoleRepository_Update(t *testing.T) {
	ts := now()

	tests := []struct {
		name    string
		role    *role.Role
		setup   func(m sqlmock.Sqlmock)
		wantErr bool
	}{
		{
			name: "success",
			role: func() *role.Role {
				r := &role.Role{Name: "editor", TenantID: 1}
				r.ID = 1
				r.CreatedAt = ts
				r.UpdatedAt = ts
				return r
			}(),
			setup: func(m sqlmock.Sqlmock) {
				m.ExpectBegin()
				m.ExpectExec(regexp.QuoteMeta("UPDATE `roles` SET")).
					WithArgs(
						sqlmock.AnyArg(), // created_at
						sqlmock.AnyArg(), // updated_at
						sqlmock.AnyArg(), // deleted_at
						"editor",
						uint(1),
						uint(1), // WHERE id = ?
					).
					WillReturnResult(sqlmock.NewResult(1, 1))
				m.ExpectCommit()
			},
			wantErr: false,
		},
		{
			name: "db error",
			role: func() *role.Role {
				r := &role.Role{Name: "editor", TenantID: 1}
				r.ID = 1
				r.CreatedAt = ts
				r.UpdatedAt = ts
				return r
			}(),
			setup: func(m sqlmock.Sqlmock) {
				m.ExpectBegin()
				m.ExpectExec(regexp.QuoteMeta("UPDATE `roles` SET")).
					WithArgs(
						sqlmock.AnyArg(),
						sqlmock.AnyArg(),
						sqlmock.AnyArg(),
						"editor",
						uint(1),
						uint(1),
					).
					WillReturnError(errors.New("update failed"))
				m.ExpectRollback()
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := newTestDB(t)
			tt.setup(mock)
			repo := role.NewRoleRepository(db)

			err := repo.Update(context.Background(), tt.role)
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
// TestRoleRepository_Delete
// ---------------------------------------------------------------------------

func TestRoleRepository_Delete(t *testing.T) {
	tests := []struct {
		name    string
		id      uint
		setup   func(m sqlmock.Sqlmock)
		wantErr bool
	}{
		{
			name: "success soft delete",
			id:   1,
			setup: func(m sqlmock.Sqlmock) {
				m.ExpectBegin()
				// GORM soft-delete issues an UPDATE setting deleted_at
				m.ExpectExec(regexp.QuoteMeta("UPDATE `roles` SET `deleted_at`")).
					WithArgs(sqlmock.AnyArg(), uint(1)).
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
				m.ExpectExec(regexp.QuoteMeta("UPDATE `roles` SET `deleted_at`")).
					WithArgs(sqlmock.AnyArg(), uint(1)).
					WillReturnError(errors.New("delete failed"))
				m.ExpectRollback()
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := newTestDB(t)
			tt.setup(mock)
			repo := role.NewRoleRepository(db)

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
// TestRoleRepository_List
// ---------------------------------------------------------------------------

func TestRoleRepository_List(t *testing.T) {
	ts := now()

	tests := []struct {
		name      string
		setup     func(m sqlmock.Sqlmock)
		wantErr   bool
		wantCount int
	}{
		{
			name: "rows returned",
			setup: func(m sqlmock.Sqlmock) {
				rows := sqlmock.NewRows(roleColumns).
					AddRow(1, ts, ts, nil, "admin", uint(1)).
					AddRow(2, ts, ts, nil, "viewer", uint(2))
				m.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `roles`")).
					WillReturnRows(rows)
			},
			wantErr:   false,
			wantCount: 2,
		},
		{
			name: "empty result",
			setup: func(m sqlmock.Sqlmock) {
				rows := sqlmock.NewRows(roleColumns)
				m.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `roles`")).
					WillReturnRows(rows)
			},
			wantErr:   false,
			wantCount: 0,
		},
		{
			name: "db error",
			setup: func(m sqlmock.Sqlmock) {
				m.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `roles`")).
					WillReturnError(errors.New("db error"))
			},
			wantErr:   true,
			wantCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := newTestDB(t)
			tt.setup(mock)
			repo := role.NewRoleRepository(db)

			got, err := repo.List(context.Background())
			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, got)
			} else {
				assert.NoError(t, err)
				assert.Len(t, got, tt.wantCount)
			}
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

// ---------------------------------------------------------------------------
// TestRoleRepository_AddAccess
// ---------------------------------------------------------------------------

func TestRoleRepository_AddAccess(t *testing.T) {
	tests := []struct {
		name    string
		access  *role.RoleAccess
		setup   func(m sqlmock.Sqlmock)
		wantErr bool
	}{
		{
			name: "success",
			access: &role.RoleAccess{
				RoleID:     1,
				AccessID:   2,
				AccessType: role.AccessTypePermission,
			},
			setup: func(m sqlmock.Sqlmock) {
				m.ExpectBegin()
				m.ExpectExec(regexp.QuoteMeta("INSERT INTO `role_accesses`")).
					WithArgs(
						sqlmock.AnyArg(), // created_at
						sqlmock.AnyArg(), // updated_at
						sqlmock.AnyArg(), // deleted_at
						uint(1),          // role_id
						uint(2),          // access_id
						role.AccessTypePermission,
					).
					WillReturnResult(sqlmock.NewResult(1, 1))
				m.ExpectCommit()
			},
			wantErr: false,
		},
		{
			name: "db error",
			access: &role.RoleAccess{
				RoleID:     1,
				AccessID:   2,
				AccessType: role.AccessTypePermission,
			},
			setup: func(m sqlmock.Sqlmock) {
				m.ExpectBegin()
				m.ExpectExec(regexp.QuoteMeta("INSERT INTO `role_accesses`")).
					WithArgs(
						sqlmock.AnyArg(),
						sqlmock.AnyArg(),
						sqlmock.AnyArg(),
						uint(1),
						uint(2),
						role.AccessTypePermission,
					).
					WillReturnError(errors.New("insert failed"))
				m.ExpectRollback()
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := newTestDB(t)
			tt.setup(mock)
			repo := role.NewRoleRepository(db)

			err := repo.AddAccess(context.Background(), tt.access)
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
// TestRoleRepository_RemoveAccess
// ---------------------------------------------------------------------------

func TestRoleRepository_RemoveAccess(t *testing.T) {
	tests := []struct {
		name       string
		roleID     uint
		accessID   uint
		accessType role.AccessType
		setup      func(m sqlmock.Sqlmock)
		wantErr    bool
	}{
		{
			name:       "success soft delete",
			roleID:     1,
			accessID:   2,
			accessType: role.AccessTypePermission,
			setup: func(m sqlmock.Sqlmock) {
				m.ExpectBegin()
				// GORM soft-delete with WHERE clause
				m.ExpectExec(regexp.QuoteMeta("UPDATE `role_accesses` SET `deleted_at`")).
					WithArgs(
						sqlmock.AnyArg(),          // deleted_at timestamp
						uint(1),                   // role_id
						uint(2),                   // access_id
						role.AccessTypePermission, // access_type
					).
					WillReturnResult(sqlmock.NewResult(1, 1))
				m.ExpectCommit()
			},
			wantErr: false,
		},
		{
			name:       "db error",
			roleID:     1,
			accessID:   2,
			accessType: role.AccessTypePermission,
			setup: func(m sqlmock.Sqlmock) {
				m.ExpectBegin()
				m.ExpectExec(regexp.QuoteMeta("UPDATE `role_accesses` SET `deleted_at`")).
					WithArgs(
						sqlmock.AnyArg(),
						uint(1),
						uint(2),
						role.AccessTypePermission,
					).
					WillReturnError(errors.New("delete failed"))
				m.ExpectRollback()
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := newTestDB(t)
			tt.setup(mock)
			repo := role.NewRoleRepository(db)

			err := repo.RemoveAccess(context.Background(), tt.roleID, tt.accessID, tt.accessType)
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
// TestRoleRepository_GetAccess
// ---------------------------------------------------------------------------

func TestRoleRepository_GetAccess(t *testing.T) {
	ts := now()

	tests := []struct {
		name      string
		roleID    uint
		setup     func(m sqlmock.Sqlmock)
		wantErr   bool
		wantCount int
	}{
		{
			name:   "rows returned",
			roleID: 1,
			setup: func(m sqlmock.Sqlmock) {
				rows := sqlmock.NewRows(accessColumns).
					AddRow(1, ts, ts, nil, uint(1), uint(10), role.AccessTypePermission).
					AddRow(2, ts, ts, nil, uint(1), uint(20), role.AccessTypeRole)
				m.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `role_accesses` WHERE role_id = ?")).
					WithArgs(uint(1)).
					WillReturnRows(rows)
			},
			wantErr:   false,
			wantCount: 2,
		},
		{
			name:   "empty result",
			roleID: 99,
			setup: func(m sqlmock.Sqlmock) {
				rows := sqlmock.NewRows(accessColumns)
				m.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `role_accesses` WHERE role_id = ?")).
					WithArgs(uint(99)).
					WillReturnRows(rows)
			},
			wantErr:   false,
			wantCount: 0,
		},
		{
			name:   "db error",
			roleID: 1,
			setup: func(m sqlmock.Sqlmock) {
				m.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `role_accesses` WHERE role_id = ?")).
					WithArgs(uint(1)).
					WillReturnError(errors.New("db error"))
			},
			wantErr:   true,
			wantCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := newTestDB(t)
			tt.setup(mock)
			repo := role.NewRoleRepository(db)

			got, err := repo.GetAccess(context.Background(), tt.roleID)
			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, got)
			} else {
				assert.NoError(t, err)
				assert.Len(t, got, tt.wantCount)
			}
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
