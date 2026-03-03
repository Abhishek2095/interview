package transaction_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/Abhishek2095/interview/internal/platform/apperr"
	"github.com/Abhishek2095/interview/internal/platform/model"
	"github.com/Abhishek2095/interview/internal/transaction"
	"github.com/Abhishek2095/interview/internal/transaction/txnmock"
)

func TestServiceCreate(t *testing.T) {
	tests := []struct {
		name         string
		input        *transaction.CreateTransactionInput
		mockSetup    func(repo *txnmock.MockTransactionRepository, creator *txnmock.MockTransactionCreator)
		wantTxn      *transaction.Transaction
		wantErr      bool
		wantErrMatch error
	}{
		{
			name: "success - delegates to creator",
			input: &transaction.CreateTransactionInput{
				GroupID:  "group-1",
				UserID:   "user-1",
				Amount:   10000,
				SplitWay: transaction.SplitEqual,
				Splits: []transaction.SplitInput{
					{UserID: "user-1", Amount: 5000},
					{UserID: "user-2", Amount: 5000},
				},
			},
			mockSetup: func(repo *txnmock.MockTransactionRepository, creator *txnmock.MockTransactionCreator) {
				creator.EXPECT().CreateTransaction(mock.Anything, mock.Anything).Return(&transaction.Transaction{
					BaseModel: model.BaseModel{ID: "txn-1"},
					GroupID:   "group-1",
					UserID:    "user-1",
					Amount:    10000,
					SplitWay:  transaction.SplitEqual,
				}, nil)
			},
			wantTxn: &transaction.Transaction{
				BaseModel: model.BaseModel{ID: "txn-1"},
				GroupID:   "group-1",
				UserID:    "user-1",
				Amount:    10000,
				SplitWay:  transaction.SplitEqual,
			},
		},
		{
			name: "creator returns validation error",
			input: &transaction.CreateTransactionInput{
				GroupID:  "group-1",
				UserID:   "user-1",
				Amount:   -100,
				SplitWay: transaction.SplitEqual,
			},
			mockSetup: func(repo *txnmock.MockTransactionRepository, creator *txnmock.MockTransactionCreator) {
				creator.EXPECT().CreateTransaction(mock.Anything, mock.Anything).
					Return(nil, apperr.NewValidation("amount must be positive"))
			},
			wantErr:      true,
			wantErrMatch: apperr.ErrValidation,
		},
		{
			name: "creator returns internal error",
			input: &transaction.CreateTransactionInput{
				GroupID:  "group-1",
				UserID:   "user-1",
				Amount:   10000,
				SplitWay: transaction.SplitEqual,
			},
			mockSetup: func(repo *txnmock.MockTransactionRepository, creator *txnmock.MockTransactionCreator) {
				creator.EXPECT().CreateTransaction(mock.Anything, mock.Anything).
					Return(nil, errors.New("db connection failed"))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := txnmock.NewMockTransactionRepository(t)
			mockCreator := txnmock.NewMockTransactionCreator(t)
			tt.mockSetup(mockRepo, mockCreator)

			svc := transaction.NewService(mockRepo, mockCreator)
			result, err := svc.Create(context.Background(), tt.input)

			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, result)
				if tt.wantErrMatch != nil {
					assert.True(t, errors.Is(err, tt.wantErrMatch), "expected error wrapping %v, got %v", tt.wantErrMatch, err)
				}
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.wantTxn, result)
		})
	}
}

func TestServiceList(t *testing.T) {
	tests := []struct {
		name      string
		mockSetup func(repo *txnmock.MockTransactionRepository)
		wantTxns  []transaction.Transaction
		wantErr   bool
	}{
		{
			name: "success",
			mockSetup: func(repo *txnmock.MockTransactionRepository) {
				repo.EXPECT().List(mock.Anything).Return([]transaction.Transaction{
					{BaseModel: model.BaseModel{ID: "txn-1"}, GroupID: "group-1", Amount: 10000},
					{BaseModel: model.BaseModel{ID: "txn-2"}, GroupID: "group-1", Amount: 20000},
				}, nil)
			},
			wantTxns: []transaction.Transaction{
				{BaseModel: model.BaseModel{ID: "txn-1"}, GroupID: "group-1", Amount: 10000},
				{BaseModel: model.BaseModel{ID: "txn-2"}, GroupID: "group-1", Amount: 20000},
			},
		},
		{
			name: "repo error",
			mockSetup: func(repo *txnmock.MockTransactionRepository) {
				repo.EXPECT().List(mock.Anything).Return(nil, errors.New("db error"))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := txnmock.NewMockTransactionRepository(t)
			mockCreator := txnmock.NewMockTransactionCreator(t)
			tt.mockSetup(mockRepo)

			svc := transaction.NewService(mockRepo, mockCreator)
			result, err := svc.List(context.Background())

			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, result)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.wantTxns, result)
		})
	}
}

func TestServiceGetByID(t *testing.T) {
	tests := []struct {
		name         string
		id           string
		mockSetup    func(repo *txnmock.MockTransactionRepository)
		wantTxn      *transaction.Transaction
		wantErr      bool
		wantErrMatch error
	}{
		{
			name: "success",
			id:   "txn-1",
			mockSetup: func(repo *txnmock.MockTransactionRepository) {
				repo.EXPECT().GetByID(mock.Anything, "txn-1").Return(&transaction.Transaction{
					BaseModel: model.BaseModel{ID: "txn-1"},
					GroupID:   "group-1",
					Amount:    10000,
				}, nil)
			},
			wantTxn: &transaction.Transaction{
				BaseModel: model.BaseModel{ID: "txn-1"},
				GroupID:   "group-1",
				Amount:    10000,
			},
		},
		{
			name: "not found - repo returns ErrNotFound which maps to apperr.ErrNotFound",
			id:   "nonexistent",
			mockSetup: func(repo *txnmock.MockTransactionRepository) {
				repo.EXPECT().GetByID(mock.Anything, "nonexistent").Return(nil, transaction.ErrNotFound)
			},
			wantErr:      true,
			wantErrMatch: apperr.ErrNotFound,
		},
		{
			name: "repo error",
			id:   "txn-1",
			mockSetup: func(repo *txnmock.MockTransactionRepository) {
				repo.EXPECT().GetByID(mock.Anything, "txn-1").Return(nil, errors.New("db error"))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := txnmock.NewMockTransactionRepository(t)
			mockCreator := txnmock.NewMockTransactionCreator(t)
			tt.mockSetup(mockRepo)

			svc := transaction.NewService(mockRepo, mockCreator)
			result, err := svc.GetByID(context.Background(), tt.id)

			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, result)
				if tt.wantErrMatch != nil {
					assert.True(t, errors.Is(err, tt.wantErrMatch), "expected error wrapping %v, got %v", tt.wantErrMatch, err)
				}
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.wantTxn, result)
		})
	}
}

func TestServiceUpdate(t *testing.T) {
	fixedTime := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name         string
		id           string
		input        *transaction.Transaction
		mockSetup    func(repo *txnmock.MockTransactionRepository)
		wantErr      bool
		wantErrMatch error
		checkResult  func(t *testing.T, result *transaction.Transaction)
	}{
		{
			name: "success - preserves ID and CreatedAt from existing",
			id:   "txn-1",
			input: &transaction.Transaction{
				GroupID:  "group-1",
				UserID:   "user-1",
				Amount:   20000,
				SplitWay: transaction.SplitSpecific,
			},
			mockSetup: func(repo *txnmock.MockTransactionRepository) {
				repo.EXPECT().GetByID(mock.Anything, "txn-1").Return(&transaction.Transaction{
					BaseModel: model.BaseModel{
						ID:        "txn-1",
						CreatedAt: fixedTime,
					},
					GroupID:  "group-1",
					UserID:   "user-1",
					Amount:   10000,
					SplitWay: transaction.SplitEqual,
				}, nil)
				repo.EXPECT().Update(mock.Anything, mock.Anything).Run(func(ctx context.Context, txn *transaction.Transaction) {
					assert.Equal(t, "txn-1", txn.ID, "ID should be preserved from existing")
					assert.Equal(t, fixedTime, txn.CreatedAt, "CreatedAt should be preserved from existing")
				}).Return(nil)
			},
			checkResult: func(t *testing.T, result *transaction.Transaction) {
				assert.Equal(t, "txn-1", result.ID)
				assert.Equal(t, fixedTime, result.CreatedAt)
				assert.Equal(t, int64(20000), result.Amount)
				assert.Equal(t, transaction.SplitSpecific, result.SplitWay)
			},
		},
		{
			name: "not found",
			id:   "nonexistent",
			input: &transaction.Transaction{
				GroupID: "group-1",
				Amount:  20000,
			},
			mockSetup: func(repo *txnmock.MockTransactionRepository) {
				repo.EXPECT().GetByID(mock.Anything, "nonexistent").Return(nil, transaction.ErrNotFound)
			},
			wantErr:      true,
			wantErrMatch: apperr.ErrNotFound,
		},
		{
			name: "repo error on save",
			id:   "txn-1",
			input: &transaction.Transaction{
				GroupID: "group-1",
				Amount:  20000,
			},
			mockSetup: func(repo *txnmock.MockTransactionRepository) {
				repo.EXPECT().GetByID(mock.Anything, "txn-1").Return(&transaction.Transaction{
					BaseModel: model.BaseModel{
						ID:        "txn-1",
						CreatedAt: fixedTime,
					},
					GroupID: "group-1",
					Amount:  10000,
				}, nil)
				repo.EXPECT().Update(mock.Anything, mock.Anything).Return(errors.New("db write error"))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := txnmock.NewMockTransactionRepository(t)
			mockCreator := txnmock.NewMockTransactionCreator(t)
			tt.mockSetup(mockRepo)

			svc := transaction.NewService(mockRepo, mockCreator)
			result, err := svc.Update(context.Background(), tt.id, tt.input)

			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, result)
				if tt.wantErrMatch != nil {
					assert.True(t, errors.Is(err, tt.wantErrMatch), "expected error wrapping %v, got %v", tt.wantErrMatch, err)
				}
				return
			}

			require.NoError(t, err)
			require.NotNil(t, result)
			if tt.checkResult != nil {
				tt.checkResult(t, result)
			}
		})
	}
}

func TestServiceDelete(t *testing.T) {
	tests := []struct {
		name         string
		id           string
		mockSetup    func(repo *txnmock.MockTransactionRepository)
		wantErr      bool
		wantErrMatch error
	}{
		{
			name: "success",
			id:   "txn-1",
			mockSetup: func(repo *txnmock.MockTransactionRepository) {
				repo.EXPECT().GetByID(mock.Anything, "txn-1").Return(&transaction.Transaction{
					BaseModel: model.BaseModel{ID: "txn-1"},
				}, nil)
				repo.EXPECT().Delete(mock.Anything, "txn-1").Return(nil)
			},
		},
		{
			name: "not found",
			id:   "nonexistent",
			mockSetup: func(repo *txnmock.MockTransactionRepository) {
				repo.EXPECT().GetByID(mock.Anything, "nonexistent").Return(nil, transaction.ErrNotFound)
			},
			wantErr:      true,
			wantErrMatch: apperr.ErrNotFound,
		},
		{
			name: "repo error on GetByID",
			id:   "txn-1",
			mockSetup: func(repo *txnmock.MockTransactionRepository) {
				repo.EXPECT().GetByID(mock.Anything, "txn-1").Return(nil, errors.New("db error"))
			},
			wantErr: true,
		},
		{
			name: "repo error on Delete",
			id:   "txn-1",
			mockSetup: func(repo *txnmock.MockTransactionRepository) {
				repo.EXPECT().GetByID(mock.Anything, "txn-1").Return(&transaction.Transaction{
					BaseModel: model.BaseModel{ID: "txn-1"},
				}, nil)
				repo.EXPECT().Delete(mock.Anything, "txn-1").Return(errors.New("delete failed"))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := txnmock.NewMockTransactionRepository(t)
			mockCreator := txnmock.NewMockTransactionCreator(t)
			tt.mockSetup(mockRepo)

			svc := transaction.NewService(mockRepo, mockCreator)
			err := svc.Delete(context.Background(), tt.id)

			if tt.wantErr {
				require.Error(t, err)
				if tt.wantErrMatch != nil {
					assert.True(t, errors.Is(err, tt.wantErrMatch), "expected error wrapping %v, got %v", tt.wantErrMatch, err)
				}
				return
			}

			assert.NoError(t, err)
		})
	}
}
