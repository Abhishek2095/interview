package resource_test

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

	"github.com/Abhishek2095/interview/internal/resource"
)

// newTestDB opens a go-sqlmock-backed *gorm.DB suitable for repository tests.
// The returned cleanup function must be deferred by the caller.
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

// resourceColumns returns the column set used in SELECT result sets.
func resourceColumns() []string {
	return []string{"id", "created_at", "updated_at", "deleted_at", "tenant_id", "resource_type"}
}

// resourceRow builds a single sqlmock row for a Resource.
func resourceRow(mock sqlmock.Sqlmock, id uint, tenantID uint, resourceType string) *sqlmock.Rows {
	return mock.NewRows(resourceColumns()).
		AddRow(id, time.Now(), time.Now(), nil, tenantID, resourceType)
}

// ---------------------------------------------------------------------------
// TestResourceRepository_Create
// ---------------------------------------------------------------------------

func TestResourceRepository_Create(t *testing.T) {
	tests := []struct {
		name      string
		resource  *resource.Resource
		setupMock func(m sqlmock.Sqlmock)
		wantErr   bool
	}{
		{
			name: "success",
			resource: &resource.Resource{
				TenantID:     1,
				ResourceType: "document",
			},
			setupMock: func(m sqlmock.Sqlmock) {
				m.ExpectBegin()
				m.ExpectExec(regexp.QuoteMeta("INSERT INTO `resources`")).
					WithArgs(
						sqlmock.AnyArg(), // created_at
						sqlmock.AnyArg(), // updated_at
						sqlmock.AnyArg(), // deleted_at
						uint(1),          // tenant_id
						"document",       // resource_type
					).
					WillReturnResult(sqlmock.NewResult(1, 1))
				m.ExpectCommit()
			},
			wantErr: false,
		},
		{
			name: "db error",
			resource: &resource.Resource{
				TenantID:     2,
				ResourceType: "image",
			},
			setupMock: func(m sqlmock.Sqlmock) {
				m.ExpectBegin()
				m.ExpectExec(regexp.QuoteMeta("INSERT INTO `resources`")).
					WithArgs(
						sqlmock.AnyArg(),
						sqlmock.AnyArg(),
						sqlmock.AnyArg(),
						uint(2),
						"image",
					).
					WillReturnError(errors.New("connection refused"))
				m.ExpectRollback()
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gormDB, mock := newTestDB(t)
			tt.setupMock(mock)

			repo := resource.NewResourceRepository(gormDB)
			err := repo.Create(context.Background(), tt.resource)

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
// TestResourceRepository_GetByID
// ---------------------------------------------------------------------------

func TestResourceRepository_GetByID(t *testing.T) {
	tests := []struct {
		name      string
		id        uint
		setupMock func(m sqlmock.Sqlmock)
		wantErr   bool
		wantNil   bool
	}{
		{
			name: "found",
			id:   1,
			setupMock: func(m sqlmock.Sqlmock) {
				rows := resourceRow(m, 1, 10, "document")
				m.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `resources`")).
					WithArgs(uint64(1), 1).
					WillReturnRows(rows)
			},
			wantErr: false,
			wantNil: false,
		},
		{
			name: "not found",
			id:   99,
			setupMock: func(m sqlmock.Sqlmock) {
				m.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `resources`")).
					WithArgs(uint64(99), 1).
					WillReturnRows(sqlmock.NewRows(resourceColumns()))
			},
			wantErr: true,
			wantNil: true,
		},
		{
			name: "db error",
			id:   5,
			setupMock: func(m sqlmock.Sqlmock) {
				m.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `resources`")).
					WithArgs(uint64(5), 1).
					WillReturnError(errors.New("query failed"))
			},
			wantErr: true,
			wantNil: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gormDB, mock := newTestDB(t)
			tt.setupMock(mock)

			repo := resource.NewResourceRepository(gormDB)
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
				assert.Equal(t, tt.id, got.ID)
			}
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

// ---------------------------------------------------------------------------
// TestResourceRepository_GetByTenantID
// ---------------------------------------------------------------------------

func TestResourceRepository_GetByTenantID(t *testing.T) {
	tests := []struct {
		name      string
		tenantID  uint
		setupMock func(m sqlmock.Sqlmock)
		wantErr   bool
		wantLen   int
	}{
		{
			name:     "rows returned",
			tenantID: 10,
			setupMock: func(m sqlmock.Sqlmock) {
				rows := m.NewRows(resourceColumns()).
					AddRow(1, time.Now(), time.Now(), nil, 10, "document").
					AddRow(2, time.Now(), time.Now(), nil, 10, "image")
				m.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `resources`")).
					WithArgs(uint(10)).
					WillReturnRows(rows)
			},
			wantErr: false,
			wantLen: 2,
		},
		{
			name:     "empty result",
			tenantID: 20,
			setupMock: func(m sqlmock.Sqlmock) {
				m.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `resources`")).
					WithArgs(uint(20)).
					WillReturnRows(m.NewRows(resourceColumns()))
			},
			wantErr: false,
			wantLen: 0,
		},
		{
			name:     "db error",
			tenantID: 30,
			setupMock: func(m sqlmock.Sqlmock) {
				m.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `resources`")).
					WithArgs(uint(30)).
					WillReturnError(errors.New("timeout"))
			},
			wantErr: true,
			wantLen: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gormDB, mock := newTestDB(t)
			tt.setupMock(mock)

			repo := resource.NewResourceRepository(gormDB)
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
// TestResourceRepository_Update
// ---------------------------------------------------------------------------

func TestResourceRepository_Update(t *testing.T) {
	now := time.Now()
	tests := []struct {
		name      string
		resource  *resource.Resource
		setupMock func(m sqlmock.Sqlmock)
		wantErr   bool
	}{
		{
			name: "success",
			resource: func() *resource.Resource {
				r := &resource.Resource{
					TenantID:     1,
					ResourceType: "video",
				}
				r.ID = 3
				r.CreatedAt = now
				r.UpdatedAt = now
				return r
			}(),
			setupMock: func(m sqlmock.Sqlmock) {
				m.ExpectBegin()
				m.ExpectExec(regexp.QuoteMeta("UPDATE `resources`")).
					WithArgs(
						sqlmock.AnyArg(), // created_at
						sqlmock.AnyArg(), // updated_at
						sqlmock.AnyArg(), // deleted_at
						uint(1),          // tenant_id
						"video",          // resource_type
						uint(3),          // id (WHERE)
					).
					WillReturnResult(sqlmock.NewResult(1, 1))
				m.ExpectCommit()
			},
			wantErr: false,
		},
		{
			name: "db error",
			resource: func() *resource.Resource {
				r := &resource.Resource{
					TenantID:     2,
					ResourceType: "audio",
				}
				r.ID = 7
				return r
			}(),
			setupMock: func(m sqlmock.Sqlmock) {
				m.ExpectBegin()
				m.ExpectExec(regexp.QuoteMeta("UPDATE `resources`")).
					WithArgs(
						sqlmock.AnyArg(),
						sqlmock.AnyArg(),
						sqlmock.AnyArg(),
						uint(2),
						"audio",
						uint(7),
					).
					WillReturnError(errors.New("deadlock"))
				m.ExpectRollback()
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gormDB, mock := newTestDB(t)
			tt.setupMock(mock)

			repo := resource.NewResourceRepository(gormDB)
			err := repo.Update(context.Background(), tt.resource)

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
// TestResourceRepository_Delete
// ---------------------------------------------------------------------------

func TestResourceRepository_Delete(t *testing.T) {
	tests := []struct {
		name      string
		id        uint
		setupMock func(m sqlmock.Sqlmock)
		wantErr   bool
	}{
		{
			name: "success (soft delete)",
			id:   4,
			setupMock: func(m sqlmock.Sqlmock) {
				// GORM soft-delete issues an UPDATE setting deleted_at.
				m.ExpectBegin()
				m.ExpectExec(regexp.QuoteMeta("UPDATE `resources`")).
					WithArgs(
						sqlmock.AnyArg(), // deleted_at timestamp
						uint(4),          // id
					).
					WillReturnResult(sqlmock.NewResult(1, 1))
				m.ExpectCommit()
			},
			wantErr: false,
		},
		{
			name: "db error",
			id:   8,
			setupMock: func(m sqlmock.Sqlmock) {
				m.ExpectBegin()
				m.ExpectExec(regexp.QuoteMeta("UPDATE `resources`")).
					WithArgs(
						sqlmock.AnyArg(),
						uint(8),
					).
					WillReturnError(errors.New("disk full"))
				m.ExpectRollback()
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gormDB, mock := newTestDB(t)
			tt.setupMock(mock)

			repo := resource.NewResourceRepository(gormDB)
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
// TestResourceRepository_List
// ---------------------------------------------------------------------------

func TestResourceRepository_List(t *testing.T) {
	tests := []struct {
		name      string
		setupMock func(m sqlmock.Sqlmock)
		wantErr   bool
		wantLen   int
	}{
		{
			name: "rows returned",
			setupMock: func(m sqlmock.Sqlmock) {
				rows := m.NewRows(resourceColumns()).
					AddRow(1, time.Now(), time.Now(), nil, 1, "document").
					AddRow(2, time.Now(), time.Now(), nil, 2, "image").
					AddRow(3, time.Now(), time.Now(), nil, 1, "video")
				m.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `resources`")).
					WillReturnRows(rows)
			},
			wantErr: false,
			wantLen: 3,
		},
		{
			name: "empty result",
			setupMock: func(m sqlmock.Sqlmock) {
				m.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `resources`")).
					WillReturnRows(m.NewRows(resourceColumns()))
			},
			wantErr: false,
			wantLen: 0,
		},
		{
			name: "db error",
			setupMock: func(m sqlmock.Sqlmock) {
				m.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `resources`")).
					WillReturnError(errors.New("connection lost"))
			},
			wantErr: true,
			wantLen: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gormDB, mock := newTestDB(t)
			tt.setupMock(mock)

			repo := resource.NewResourceRepository(gormDB)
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
