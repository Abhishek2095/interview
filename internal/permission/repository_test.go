package permission_test

import (
	"context"
	"errors"
	"regexp"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"github.com/Abhishek2095/interview/internal/permission"
)

// newTestDB opens a go-sqlmock backed *gorm.DB suitable for repository tests.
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

func permColumns() []string {
	return []string{"id", "created_at", "updated_at", "deleted_at", "name", "tenant_id", "resource_type", "resource_id", "access_level"}
}

func permRow(p permission.Permission) *sqlmock.Rows {
	rows := sqlmock.NewRows(permColumns()).
		AddRow(p.ID, p.CreatedAt, p.UpdatedAt, nil, p.Name, p.TenantID, p.ResourceType, p.ResourceID, string(p.AccessLevel))
	return rows
}

// ---------------------------------------------------------------------------
// TestPermissionRepository_Create
// ---------------------------------------------------------------------------

func TestPermissionRepository_Create(t *testing.T) {
	now := time.Now()
	tests := []struct {
		name    string
		perm    *permission.Permission
		setup   func(mock sqlmock.Sqlmock, p *permission.Permission)
		wantErr bool
	}{
		{
			name: "success",
			perm: &permission.Permission{
				Name:         "read-doc",
				TenantID:     1,
				ResourceType: "doc",
				ResourceID:   "abc",
				AccessLevel:  permission.AccessLevelRead,
			},
			setup: func(m sqlmock.Sqlmock, p *permission.Permission) {
				m.ExpectBegin()
				// GORM omits the zero-value auto-increment id from INSERT args.
				m.ExpectExec(regexp.QuoteMeta("INSERT INTO `permissions`")).
					WithArgs(
						sqlmock.AnyArg(), // created_at
						sqlmock.AnyArg(), // updated_at
						sqlmock.AnyArg(), // deleted_at
						p.Name,
						p.TenantID,
						p.ResourceType,
						p.ResourceID,
						string(p.AccessLevel),
					).
					WillReturnResult(sqlmock.NewResult(1, 1))
				m.ExpectCommit()
			},
			wantErr: false,
		},
		{
			name: "db error",
			perm: &permission.Permission{
				Name:         "write-doc",
				TenantID:     2,
				ResourceType: "doc",
				ResourceID:   "xyz",
				AccessLevel:  permission.AccessLevelWrite,
			},
			setup: func(m sqlmock.Sqlmock, p *permission.Permission) {
				m.ExpectBegin()
				m.ExpectExec(regexp.QuoteMeta("INSERT INTO `permissions`")).
					WithArgs(
						sqlmock.AnyArg(),
						sqlmock.AnyArg(),
						sqlmock.AnyArg(),
						p.Name,
						p.TenantID,
						p.ResourceType,
						p.ResourceID,
						string(p.AccessLevel),
					).
					WillReturnError(errors.New("db error"))
				m.ExpectRollback()
			},
			wantErr: true,
		},
	}

	_ = now
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := newTestDB(t)
			tt.setup(mock, tt.perm)
			repo := permission.NewPermissionRepository(db)
			err := repo.Create(context.Background(), tt.perm)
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
// TestPermissionRepository_GetByID
// ---------------------------------------------------------------------------

func TestPermissionRepository_GetByID(t *testing.T) {
	found := permission.Permission{
		Name:         "admin-doc",
		TenantID:     10,
		ResourceType: "doc",
		ResourceID:   "1",
		AccessLevel:  permission.AccessLevelAdmin,
	}
	found.ID = 5

	tests := []struct {
		name    string
		id      uint
		setup   func(mock sqlmock.Sqlmock)
		want    *permission.Permission
		wantErr bool
	}{
		{
			name: "found",
			id:   5,
			setup: func(m sqlmock.Sqlmock) {
				m.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `permissions`")).
					WithArgs(5, 1).
					WillReturnRows(permRow(found))
			},
			want:    &found,
			wantErr: false,
		},
		{
			name: "not found",
			id:   99,
			setup: func(m sqlmock.Sqlmock) {
				m.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `permissions`")).
					WithArgs(99, 1).
					WillReturnRows(sqlmock.NewRows(permColumns()))
			},
			want:    nil,
			wantErr: true,
		},
		{
			name: "db error",
			id:   1,
			setup: func(m sqlmock.Sqlmock) {
				m.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `permissions`")).
					WithArgs(1, 1).
					WillReturnError(errors.New("connection lost"))
			},
			want:    nil,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := newTestDB(t)
			tt.setup(mock)
			repo := permission.NewPermissionRepository(db)
			got, err := repo.GetByID(context.Background(), tt.id)
			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, got)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.want.ID, got.ID)
				assert.Equal(t, tt.want.Name, got.Name)
			}
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

// ---------------------------------------------------------------------------
// TestPermissionRepository_GetByIDs
// ---------------------------------------------------------------------------

func TestPermissionRepository_GetByIDs(t *testing.T) {
	p1 := permission.Permission{Name: "p1", TenantID: 1, ResourceType: "doc", ResourceID: "1", AccessLevel: permission.AccessLevelRead}
	p1.ID = 1
	p2 := permission.Permission{Name: "p2", TenantID: 1, ResourceType: "doc", ResourceID: "2", AccessLevel: permission.AccessLevelWrite}
	p2.ID = 2

	tests := []struct {
		name      string
		ids       []uint
		setup     func(mock sqlmock.Sqlmock)
		wantLen   int
		wantErr   bool
		noDBCall  bool
	}{
		{
			name: "multiple IDs found",
			ids:  []uint{1, 2},
			setup: func(m sqlmock.Sqlmock) {
				rows := sqlmock.NewRows(permColumns()).
					AddRow(p1.ID, p1.CreatedAt, p1.UpdatedAt, nil, p1.Name, p1.TenantID, p1.ResourceType, p1.ResourceID, string(p1.AccessLevel)).
					AddRow(p2.ID, p2.CreatedAt, p2.UpdatedAt, nil, p2.Name, p2.TenantID, p2.ResourceType, p2.ResourceID, string(p2.AccessLevel))
				m.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `permissions`")).
					WithArgs(1, 2).
					WillReturnRows(rows)
			},
			wantLen: 2,
			wantErr: false,
		},
		{
			name:     "empty IDs slice returns immediately with empty",
			ids:      []uint{},
			setup:    func(m sqlmock.Sqlmock) { /* no DB call expected */ },
			wantLen:  0,
			wantErr:  false,
			noDBCall: true,
		},
		{
			name: "single id",
			ids:  []uint{1},
			setup: func(m sqlmock.Sqlmock) {
				rows := sqlmock.NewRows(permColumns()).
					AddRow(p1.ID, p1.CreatedAt, p1.UpdatedAt, nil, p1.Name, p1.TenantID, p1.ResourceType, p1.ResourceID, string(p1.AccessLevel))
				m.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `permissions`")).
					WithArgs(1).
					WillReturnRows(rows)
			},
			wantLen: 1,
			wantErr: false,
		},
		{
			name: "db error",
			ids:  []uint{1, 2},
			setup: func(m sqlmock.Sqlmock) {
				m.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `permissions`")).
					WithArgs(1, 2).
					WillReturnError(errors.New("db error"))
			},
			wantLen: 0,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := newTestDB(t)
			tt.setup(mock)
			repo := permission.NewPermissionRepository(db)
			got, err := repo.GetByIDs(context.Background(), tt.ids)
			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, got)
			} else {
				require.NoError(t, err)
				assert.Len(t, got, tt.wantLen)
			}
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

// ---------------------------------------------------------------------------
// TestPermissionRepository_GetByTenantID
// ---------------------------------------------------------------------------

func TestPermissionRepository_GetByTenantID(t *testing.T) {
	p1 := permission.Permission{Name: "p1", TenantID: 7, ResourceType: "doc", ResourceID: "1", AccessLevel: permission.AccessLevelRead}
	p1.ID = 10

	tests := []struct {
		name     string
		tenantID uint
		setup    func(mock sqlmock.Sqlmock)
		wantLen  int
		wantErr  bool
	}{
		{
			name:     "rows returned",
			tenantID: 7,
			setup: func(m sqlmock.Sqlmock) {
				rows := sqlmock.NewRows(permColumns()).
					AddRow(p1.ID, p1.CreatedAt, p1.UpdatedAt, nil, p1.Name, p1.TenantID, p1.ResourceType, p1.ResourceID, string(p1.AccessLevel))
				m.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `permissions`")).
					WithArgs(7).
					WillReturnRows(rows)
			},
			wantLen: 1,
			wantErr: false,
		},
		{
			name:     "empty result",
			tenantID: 99,
			setup: func(m sqlmock.Sqlmock) {
				m.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `permissions`")).
					WithArgs(99).
					WillReturnRows(sqlmock.NewRows(permColumns()))
			},
			wantLen: 0,
			wantErr: false,
		},
		{
			name:     "db error",
			tenantID: 1,
			setup: func(m sqlmock.Sqlmock) {
				m.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `permissions`")).
					WithArgs(1).
					WillReturnError(errors.New("timeout"))
			},
			wantLen: 0,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := newTestDB(t)
			tt.setup(mock)
			repo := permission.NewPermissionRepository(db)
			got, err := repo.GetByTenantID(context.Background(), tt.tenantID)
			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, got)
			} else {
				require.NoError(t, err)
				assert.Len(t, got, tt.wantLen)
			}
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

// ---------------------------------------------------------------------------
// TestPermissionRepository_Update
// ---------------------------------------------------------------------------

func TestPermissionRepository_Update(t *testing.T) {
	perm := &permission.Permission{
		Name:         "updated-name",
		TenantID:     3,
		ResourceType: "file",
		ResourceID:   "f1",
		AccessLevel:  permission.AccessLevelWrite,
	}
	perm.ID = 8

	tests := []struct {
		name    string
		setup   func(mock sqlmock.Sqlmock)
		wantErr bool
	}{
		{
			name: "success",
			setup: func(m sqlmock.Sqlmock) {
				m.ExpectBegin()
				m.ExpectExec(regexp.QuoteMeta("UPDATE `permissions`")).
					WithArgs(
						sqlmock.AnyArg(), // created_at
						sqlmock.AnyArg(), // updated_at
						sqlmock.AnyArg(), // deleted_at
						perm.Name,
						perm.TenantID,
						perm.ResourceType,
						perm.ResourceID,
						string(perm.AccessLevel),
						perm.ID,
					).
					WillReturnResult(sqlmock.NewResult(1, 1))
				m.ExpectCommit()
			},
			wantErr: false,
		},
		{
			name: "db error",
			setup: func(m sqlmock.Sqlmock) {
				m.ExpectBegin()
				m.ExpectExec(regexp.QuoteMeta("UPDATE `permissions`")).
					WithArgs(
						sqlmock.AnyArg(),
						sqlmock.AnyArg(),
						sqlmock.AnyArg(),
						perm.Name,
						perm.TenantID,
						perm.ResourceType,
						perm.ResourceID,
						string(perm.AccessLevel),
						perm.ID,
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
			repo := permission.NewPermissionRepository(db)
			err := repo.Update(context.Background(), perm)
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
// TestPermissionRepository_Delete
// ---------------------------------------------------------------------------

func TestPermissionRepository_Delete(t *testing.T) {
	tests := []struct {
		name    string
		id      uint
		setup   func(mock sqlmock.Sqlmock)
		wantErr bool
	}{
		{
			name: "success",
			id:   3,
			setup: func(m sqlmock.Sqlmock) {
				m.ExpectBegin()
				// GORM soft-delete issues an UPDATE setting deleted_at
				m.ExpectExec(regexp.QuoteMeta("UPDATE `permissions`")).
					WithArgs(sqlmock.AnyArg(), 3).
					WillReturnResult(sqlmock.NewResult(1, 1))
				m.ExpectCommit()
			},
			wantErr: false,
		},
		{
			name: "db error",
			id:   4,
			setup: func(m sqlmock.Sqlmock) {
				m.ExpectBegin()
				m.ExpectExec(regexp.QuoteMeta("UPDATE `permissions`")).
					WithArgs(sqlmock.AnyArg(), 4).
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
			repo := permission.NewPermissionRepository(db)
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
// TestPermissionRepository_List
// ---------------------------------------------------------------------------

func TestPermissionRepository_List(t *testing.T) {
	p1 := permission.Permission{Name: "p1", TenantID: 1, ResourceType: "doc", ResourceID: "1", AccessLevel: permission.AccessLevelRead}
	p1.ID = 1
	p2 := permission.Permission{Name: "p2", TenantID: 2, ResourceType: "file", ResourceID: "2", AccessLevel: permission.AccessLevelAdmin}
	p2.ID = 2

	tests := []struct {
		name    string
		setup   func(mock sqlmock.Sqlmock)
		wantLen int
		wantErr bool
	}{
		{
			name: "rows returned",
			setup: func(m sqlmock.Sqlmock) {
				rows := sqlmock.NewRows(permColumns()).
					AddRow(p1.ID, p1.CreatedAt, p1.UpdatedAt, nil, p1.Name, p1.TenantID, p1.ResourceType, p1.ResourceID, string(p1.AccessLevel)).
					AddRow(p2.ID, p2.CreatedAt, p2.UpdatedAt, nil, p2.Name, p2.TenantID, p2.ResourceType, p2.ResourceID, string(p2.AccessLevel))
				m.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `permissions`")).
					WillReturnRows(rows)
			},
			wantLen: 2,
			wantErr: false,
		},
		{
			name: "empty result",
			setup: func(m sqlmock.Sqlmock) {
				m.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `permissions`")).
					WillReturnRows(sqlmock.NewRows(permColumns()))
			},
			wantLen: 0,
			wantErr: false,
		},
		{
			name: "db error",
			setup: func(m sqlmock.Sqlmock) {
				m.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `permissions`")).
					WillReturnError(errors.New("scan error"))
			},
			wantLen: 0,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := newTestDB(t)
			tt.setup(mock)
			repo := permission.NewPermissionRepository(db)
			got, err := repo.List(context.Background())
			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, got)
			} else {
				require.NoError(t, err)
				assert.Len(t, got, tt.wantLen)
			}
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
