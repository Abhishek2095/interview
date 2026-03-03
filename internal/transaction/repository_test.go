package transaction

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

	"github.com/Abhishek2095/interview/internal/platform/model"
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
	fixedTime := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name      string
		txn       *Transaction
		mockSetup func(mock sqlmock.Sqlmock)
		wantErr   bool
	}{
		{
			name: "success - creates transaction within db transaction",
			txn: &Transaction{
				BaseModel: model.BaseModel{ID: "txn-1", CreatedAt: fixedTime, UpdatedAt: fixedTime},
				GroupID:   "group-1",
				UserID:    "user-1",
				Amount:    10000,
				SplitWay:  SplitEqual,
				Splits: []Split{
					{
						BaseModel:     model.BaseModel{ID: "split-1", CreatedAt: fixedTime, UpdatedAt: fixedTime},
						TransactionID: "txn-1",
						UserID:        "user-1",
						Amount:        5000,
						Type:          Credit,
					},
				},
			},
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `transactions`")).
					WithArgs(
						"txn-1", fixedTime, fixedTime, nil,
						"group-1", "user-1", int64(10000), SplitEqual,
					).
					WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `splits`")).
					WithArgs(
						"split-1", fixedTime, fixedTime, nil,
						"txn-1", "user-1", int64(5000), Credit,
					).
					WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectCommit()
			},
		},
		{
			name: "error - insert fails",
			txn: &Transaction{
				BaseModel: model.BaseModel{ID: "txn-1", CreatedAt: fixedTime, UpdatedAt: fixedTime},
				GroupID:   "group-1",
				UserID:    "user-1",
				Amount:    10000,
				SplitWay:  SplitEqual,
			},
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `transactions`")).
					WillReturnError(errors.New("insert failed"))
				mock.ExpectRollback()
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := setupTestDB(t)
			tt.mockSetup(mock)

			repo := NewRepository(db)
			err := repo.Create(context.Background(), tt.txn)

			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestRepositoryGetByID(t *testing.T) {
	fixedTime := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name      string
		id        string
		mockSetup func(mock sqlmock.Sqlmock)
		wantTxn   *Transaction
		wantErr   bool
		isNotFound bool
	}{
		{
			name: "success - with preloaded splits",
			id:   "txn-1",
			mockSetup: func(mock sqlmock.Sqlmock) {
				txnRows := sqlmock.NewRows([]string{"id", "created_at", "updated_at", "deleted_at", "group_id", "user_id", "amount", "split_way"}).
					AddRow("txn-1", fixedTime, fixedTime, nil, "group-1", "user-1", int64(10000), string(SplitEqual))
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `transactions` WHERE id = ? AND `transactions`.`deleted_at` IS NULL ORDER BY `transactions`.`id` LIMIT ?")).
					WithArgs("txn-1", 1).
					WillReturnRows(txnRows)

				splitRows := sqlmock.NewRows([]string{"id", "created_at", "updated_at", "deleted_at", "transaction_id", "user_id", "amount", "type"}).
					AddRow("split-1", fixedTime, fixedTime, nil, "txn-1", "user-1", int64(5000), string(Credit)).
					AddRow("split-2", fixedTime, fixedTime, nil, "txn-1", "user-2", int64(5000), string(Debit))
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `splits` WHERE `splits`.`transaction_id` = ? AND `splits`.`deleted_at` IS NULL")).
					WithArgs("txn-1").
					WillReturnRows(splitRows)
			},
			wantTxn: &Transaction{
				BaseModel: model.BaseModel{ID: "txn-1", CreatedAt: fixedTime, UpdatedAt: fixedTime},
				GroupID:   "group-1",
				UserID:    "user-1",
				Amount:    10000,
				SplitWay:  SplitEqual,
				Splits: []Split{
					{
						BaseModel:     model.BaseModel{ID: "split-1", CreatedAt: fixedTime, UpdatedAt: fixedTime},
						TransactionID: "txn-1",
						UserID:        "user-1",
						Amount:        5000,
						Type:          Credit,
					},
					{
						BaseModel:     model.BaseModel{ID: "split-2", CreatedAt: fixedTime, UpdatedAt: fixedTime},
						TransactionID: "txn-1",
						UserID:        "user-2",
						Amount:        5000,
						Type:          Debit,
					},
				},
			},
		},
		{
			name: "not found",
			id:   "nonexistent",
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `transactions` WHERE id = ? AND `transactions`.`deleted_at` IS NULL ORDER BY `transactions`.`id` LIMIT ?")).
					WithArgs("nonexistent", 1).
					WillReturnError(gorm.ErrRecordNotFound)
			},
			wantErr:    true,
			isNotFound: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := setupTestDB(t)
			tt.mockSetup(mock)

			repo := NewRepository(db)
			result, err := repo.GetByID(context.Background(), tt.id)

			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, result)
				if tt.isNotFound {
					assert.True(t, errors.Is(err, gorm.ErrRecordNotFound))
				}
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.wantTxn, result)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestRepositoryList(t *testing.T) {
	fixedTime := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name      string
		mockSetup func(mock sqlmock.Sqlmock)
		wantTxns  []Transaction
		wantErr   bool
	}{
		{
			name: "success - with splits",
			mockSetup: func(mock sqlmock.Sqlmock) {
				txnRows := sqlmock.NewRows([]string{"id", "created_at", "updated_at", "deleted_at", "group_id", "user_id", "amount", "split_way"}).
					AddRow("txn-1", fixedTime, fixedTime, nil, "group-1", "user-1", int64(10000), string(SplitEqual)).
					AddRow("txn-2", fixedTime, fixedTime, nil, "group-1", "user-2", int64(20000), string(SplitPercentage))
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `transactions` WHERE `transactions`.`deleted_at` IS NULL")).
					WillReturnRows(txnRows)

				splitRows := sqlmock.NewRows([]string{"id", "created_at", "updated_at", "deleted_at", "transaction_id", "user_id", "amount", "type"}).
					AddRow("split-1", fixedTime, fixedTime, nil, "txn-1", "user-1", int64(5000), string(Credit)).
					AddRow("split-2", fixedTime, fixedTime, nil, "txn-2", "user-2", int64(10000), string(Debit))
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `splits` WHERE `splits`.`transaction_id` IN (?,?) AND `splits`.`deleted_at` IS NULL")).
					WithArgs("txn-1", "txn-2").
					WillReturnRows(splitRows)
			},
			wantTxns: []Transaction{
				{
					BaseModel: model.BaseModel{ID: "txn-1", CreatedAt: fixedTime, UpdatedAt: fixedTime},
					GroupID:   "group-1",
					UserID:    "user-1",
					Amount:    10000,
					SplitWay:  SplitEqual,
					Splits: []Split{
						{
							BaseModel:     model.BaseModel{ID: "split-1", CreatedAt: fixedTime, UpdatedAt: fixedTime},
							TransactionID: "txn-1",
							UserID:        "user-1",
							Amount:        5000,
							Type:          Credit,
						},
					},
				},
				{
					BaseModel: model.BaseModel{ID: "txn-2", CreatedAt: fixedTime, UpdatedAt: fixedTime},
					GroupID:   "group-1",
					UserID:    "user-2",
					Amount:    20000,
					SplitWay:  SplitPercentage,
					Splits: []Split{
						{
							BaseModel:     model.BaseModel{ID: "split-2", CreatedAt: fixedTime, UpdatedAt: fixedTime},
							TransactionID: "txn-2",
							UserID:        "user-2",
							Amount:        10000,
							Type:          Debit,
						},
					},
				},
			},
		},
		{
			name: "empty list",
			mockSetup: func(mock sqlmock.Sqlmock) {
				txnRows := sqlmock.NewRows([]string{"id", "created_at", "updated_at", "deleted_at", "group_id", "user_id", "amount", "split_way"})
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `transactions` WHERE `transactions`.`deleted_at` IS NULL")).
					WillReturnRows(txnRows)
			},
			wantTxns: []Transaction{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := setupTestDB(t)
			tt.mockSetup(mock)

			repo := NewRepository(db)
			result, err := repo.List(context.Background())

			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, result)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.wantTxns, result)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestRepositoryUpdate(t *testing.T) {
	fixedTime := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name      string
		txn       *Transaction
		mockSetup func(mock sqlmock.Sqlmock)
		wantErr   bool
	}{
		{
			name: "success - deletes old splits then saves within transaction",
			txn: &Transaction{
				BaseModel: model.BaseModel{ID: "txn-1", CreatedAt: fixedTime, UpdatedAt: fixedTime},
				GroupID:   "group-1",
				UserID:    "user-1",
				Amount:    20000,
				SplitWay:  SplitSpecific,
				Splits: []Split{
					{
						BaseModel:     model.BaseModel{ID: "split-new-1", CreatedAt: fixedTime, UpdatedAt: fixedTime},
						TransactionID: "txn-1",
						UserID:        "user-1",
						Amount:        12000,
						Type:          Credit,
					},
				},
			},
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec(regexp.QuoteMeta("UPDATE `splits` SET `deleted_at`=? WHERE transaction_id = ? AND `splits`.`deleted_at` IS NULL")).
					WithArgs(sqlmock.AnyArg(), "txn-1").
					WillReturnResult(sqlmock.NewResult(0, 2))
				mock.ExpectExec(regexp.QuoteMeta("UPDATE `transactions` SET")).
					WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `splits`")).
					WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectCommit()
			},
		},
		{
			name: "error - delete splits fails",
			txn: &Transaction{
				BaseModel: model.BaseModel{ID: "txn-1", CreatedAt: fixedTime, UpdatedAt: fixedTime},
				GroupID:   "group-1",
				UserID:    "user-1",
				Amount:    20000,
				SplitWay:  SplitSpecific,
			},
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec(regexp.QuoteMeta("UPDATE `splits` SET `deleted_at`=? WHERE transaction_id = ? AND `splits`.`deleted_at` IS NULL")).
					WithArgs(sqlmock.AnyArg(), "txn-1").
					WillReturnError(errors.New("delete splits failed"))
				mock.ExpectRollback()
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := setupTestDB(t)
			tt.mockSetup(mock)

			repo := NewRepository(db)
			err := repo.Update(context.Background(), tt.txn)

			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestRepositoryDelete(t *testing.T) {
	tests := []struct {
		name      string
		id        string
		mockSetup func(mock sqlmock.Sqlmock)
		wantErr   bool
	}{
		{
			name: "success - deletes splits then transaction within db transaction",
			id:   "txn-1",
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec(regexp.QuoteMeta("UPDATE `splits` SET `deleted_at`=? WHERE transaction_id = ? AND `splits`.`deleted_at` IS NULL")).
					WithArgs(sqlmock.AnyArg(), "txn-1").
					WillReturnResult(sqlmock.NewResult(0, 2))
				mock.ExpectExec(regexp.QuoteMeta("UPDATE `transactions` SET `deleted_at`=? WHERE id = ? AND `transactions`.`deleted_at` IS NULL")).
					WithArgs(sqlmock.AnyArg(), "txn-1").
					WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectCommit()
			},
		},
		{
			name: "error - delete splits fails",
			id:   "txn-1",
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec(regexp.QuoteMeta("UPDATE `splits` SET `deleted_at`=? WHERE transaction_id = ? AND `splits`.`deleted_at` IS NULL")).
					WithArgs(sqlmock.AnyArg(), "txn-1").
					WillReturnError(errors.New("delete splits failed"))
				mock.ExpectRollback()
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
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
