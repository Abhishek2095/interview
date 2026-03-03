package app_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/Abhishek2095/interview/internal/app"
	"github.com/Abhishek2095/interview/internal/app/appmock"
	"github.com/Abhishek2095/interview/internal/platform/apperr"
	"github.com/Abhishek2095/interview/internal/transaction"
	"github.com/Abhishek2095/interview/pkg/logger/loggermock"
)

func TestOrchestrator_CreateTransaction(t *testing.T) {
	tests := []struct {
		name      string
		input     *transaction.CreateTransactionInput
		setupMock func(
			mockUsers *appmock.MockUserValidator,
			mockGroups *appmock.MockGroupValidator,
			mockTxns *appmock.MockTransactionRepo,
			mockLog *loggermock.MockLogger,
		)
		wantErr     bool
		errSentinel error
		validate    func(t *testing.T, txn *transaction.Transaction)
	}{
		{
			name: "success with equal split",
			input: &transaction.CreateTransactionInput{
				GroupID:  "group-1",
				UserID:   "user-1",
				Amount:   3000,
				SplitWay: transaction.SplitEqual,
			},
			setupMock: func(
				mockUsers *appmock.MockUserValidator,
				mockGroups *appmock.MockGroupValidator,
				mockTxns *appmock.MockTransactionRepo,
				mockLog *loggermock.MockLogger,
			) {
				mockUsers.EXPECT().GetByID(mock.Anything, "user-1").Return(nil)
				mockGroups.EXPECT().GetByID(mock.Anything, "group-1").Return(&app.GroupInfo{
					ID:      "group-1",
					Members: []string{"user-1", "user-2", "user-3"},
				}, nil)
				mockTxns.EXPECT().Create(mock.Anything, mock.Anything).Return(nil)
			},
			wantErr: false,
			validate: func(t *testing.T, txn *transaction.Transaction) {
				assert.Equal(t, "group-1", txn.GroupID)
				assert.Equal(t, "user-1", txn.UserID)
				assert.Equal(t, int64(3000), txn.Amount)
				assert.Equal(t, transaction.SplitEqual, txn.SplitWay)
				// 1 credit + 3 debits = 4 splits
				require.Len(t, txn.Splits, 4)
				assert.Equal(t, transaction.Credit, txn.Splits[0].Type)
				assert.Equal(t, int64(3000), txn.Splits[0].Amount)
				// Each debit should be 1000
				for _, s := range txn.Splits[1:] {
					assert.Equal(t, transaction.Debit, s.Type)
					assert.Equal(t, int64(1000), s.Amount)
				}
			},
		},
		{
			name: "success with specific split",
			input: &transaction.CreateTransactionInput{
				GroupID:  "group-1",
				UserID:   "user-1",
				Amount:   3000,
				SplitWay: transaction.SplitSpecific,
				Splits: []transaction.SplitInput{
					{UserID: "user-1", Amount: 1000},
					{UserID: "user-2", Amount: 800},
					{UserID: "user-3", Amount: 1200},
				},
			},
			setupMock: func(
				mockUsers *appmock.MockUserValidator,
				mockGroups *appmock.MockGroupValidator,
				mockTxns *appmock.MockTransactionRepo,
				mockLog *loggermock.MockLogger,
			) {
				mockUsers.EXPECT().GetByID(mock.Anything, "user-1").Return(nil)
				mockGroups.EXPECT().GetByID(mock.Anything, "group-1").Return(&app.GroupInfo{
					ID:      "group-1",
					Members: []string{"user-1", "user-2", "user-3"},
				}, nil)
				mockTxns.EXPECT().Create(mock.Anything, mock.Anything).Return(nil)
			},
			wantErr: false,
			validate: func(t *testing.T, txn *transaction.Transaction) {
				assert.Equal(t, "group-1", txn.GroupID)
				assert.Equal(t, int64(3000), txn.Amount)
				assert.Equal(t, transaction.SplitSpecific, txn.SplitWay)
				require.Len(t, txn.Splits, 4) // 1 credit + 3 debits
				assert.Equal(t, transaction.Credit, txn.Splits[0].Type)
				assert.Equal(t, int64(3000), txn.Splits[0].Amount)
				// Verify specific debit amounts
				assert.Equal(t, int64(1000), txn.Splits[1].Amount)
				assert.Equal(t, int64(800), txn.Splits[2].Amount)
				assert.Equal(t, int64(1200), txn.Splits[3].Amount)
			},
		},
		{
			name: "success with percentage split",
			input: &transaction.CreateTransactionInput{
				GroupID:  "group-1",
				UserID:   "user-1",
				Amount:   10000,
				SplitWay: transaction.SplitPercentage,
				Splits: []transaction.SplitInput{
					{UserID: "user-1", Percent: 50},
					{UserID: "user-2", Percent: 30},
					{UserID: "user-3", Percent: 20},
				},
			},
			setupMock: func(
				mockUsers *appmock.MockUserValidator,
				mockGroups *appmock.MockGroupValidator,
				mockTxns *appmock.MockTransactionRepo,
				mockLog *loggermock.MockLogger,
			) {
				mockUsers.EXPECT().GetByID(mock.Anything, "user-1").Return(nil)
				mockGroups.EXPECT().GetByID(mock.Anything, "group-1").Return(&app.GroupInfo{
					ID:      "group-1",
					Members: []string{"user-1", "user-2", "user-3"},
				}, nil)
				mockTxns.EXPECT().Create(mock.Anything, mock.Anything).Return(nil)
			},
			wantErr: false,
			validate: func(t *testing.T, txn *transaction.Transaction) {
				assert.Equal(t, "group-1", txn.GroupID)
				assert.Equal(t, int64(10000), txn.Amount)
				assert.Equal(t, transaction.SplitPercentage, txn.SplitWay)
				require.Len(t, txn.Splits, 4) // 1 credit + 3 debits
				assert.Equal(t, transaction.Credit, txn.Splits[0].Type)
				assert.Equal(t, int64(10000), txn.Splits[0].Amount)
				// 50% of 10000 = 5000, 30% = 3000, 20% = 2000
				assert.Equal(t, int64(5000), txn.Splits[1].Amount)
				assert.Equal(t, int64(3000), txn.Splits[2].Amount)
				assert.Equal(t, int64(2000), txn.Splits[3].Amount)
			},
		},
		{
			name: "validation error: missing group_id",
			input: &transaction.CreateTransactionInput{
				GroupID:  "",
				UserID:   "user-1",
				Amount:   1000,
				SplitWay: transaction.SplitEqual,
			},
			setupMock: func(
				mockUsers *appmock.MockUserValidator,
				mockGroups *appmock.MockGroupValidator,
				mockTxns *appmock.MockTransactionRepo,
				mockLog *loggermock.MockLogger,
			) {
				// No mock calls expected; validation fails before any dependency is called.
			},
			wantErr:     true,
			errSentinel: apperr.ErrValidation,
		},
		{
			name: "validation error: missing user_id",
			input: &transaction.CreateTransactionInput{
				GroupID:  "group-1",
				UserID:   "",
				Amount:   1000,
				SplitWay: transaction.SplitEqual,
			},
			setupMock: func(
				mockUsers *appmock.MockUserValidator,
				mockGroups *appmock.MockGroupValidator,
				mockTxns *appmock.MockTransactionRepo,
				mockLog *loggermock.MockLogger,
			) {
			},
			wantErr:     true,
			errSentinel: apperr.ErrValidation,
		},
		{
			name: "validation error: amount <= 0",
			input: &transaction.CreateTransactionInput{
				GroupID:  "group-1",
				UserID:   "user-1",
				Amount:   0,
				SplitWay: transaction.SplitEqual,
			},
			setupMock: func(
				mockUsers *appmock.MockUserValidator,
				mockGroups *appmock.MockGroupValidator,
				mockTxns *appmock.MockTransactionRepo,
				mockLog *loggermock.MockLogger,
			) {
			},
			wantErr:     true,
			errSentinel: apperr.ErrValidation,
		},
		{
			name: "validation error: invalid split_way",
			input: &transaction.CreateTransactionInput{
				GroupID:  "group-1",
				UserID:   "user-1",
				Amount:   1000,
				SplitWay: "invalid",
			},
			setupMock: func(
				mockUsers *appmock.MockUserValidator,
				mockGroups *appmock.MockGroupValidator,
				mockTxns *appmock.MockTransactionRepo,
				mockLog *loggermock.MockLogger,
			) {
			},
			wantErr:     true,
			errSentinel: apperr.ErrValidation,
		},
		{
			name: "user not found",
			input: &transaction.CreateTransactionInput{
				GroupID:  "group-1",
				UserID:   "user-missing",
				Amount:   1000,
				SplitWay: transaction.SplitEqual,
			},
			setupMock: func(
				mockUsers *appmock.MockUserValidator,
				mockGroups *appmock.MockGroupValidator,
				mockTxns *appmock.MockTransactionRepo,
				mockLog *loggermock.MockLogger,
			) {
				mockUsers.EXPECT().GetByID(mock.Anything, "user-missing").Return(errors.New("not found"))
			},
			wantErr:     true,
			errSentinel: apperr.ErrValidation,
		},
		{
			name: "group not found",
			input: &transaction.CreateTransactionInput{
				GroupID:  "group-missing",
				UserID:   "user-1",
				Amount:   1000,
				SplitWay: transaction.SplitEqual,
			},
			setupMock: func(
				mockUsers *appmock.MockUserValidator,
				mockGroups *appmock.MockGroupValidator,
				mockTxns *appmock.MockTransactionRepo,
				mockLog *loggermock.MockLogger,
			) {
				mockUsers.EXPECT().GetByID(mock.Anything, "user-1").Return(nil)
				mockGroups.EXPECT().GetByID(mock.Anything, "group-missing").Return(nil, errors.New("not found"))
			},
			wantErr:     true,
			errSentinel: apperr.ErrValidation,
		},
		{
			name: "user is not a member of the group",
			input: &transaction.CreateTransactionInput{
				GroupID:  "group-1",
				UserID:   "user-1",
				Amount:   1000,
				SplitWay: transaction.SplitEqual,
			},
			setupMock: func(
				mockUsers *appmock.MockUserValidator,
				mockGroups *appmock.MockGroupValidator,
				mockTxns *appmock.MockTransactionRepo,
				mockLog *loggermock.MockLogger,
			) {
				mockUsers.EXPECT().GetByID(mock.Anything, "user-1").Return(nil)
				mockGroups.EXPECT().GetByID(mock.Anything, "group-1").Return(&app.GroupInfo{
					ID:      "group-1",
					Members: []string{"user-2", "user-3"}, // user-1 is NOT a member
				}, nil)
			},
			wantErr:     true,
			errSentinel: apperr.ErrValidation,
		},
		{
			name: "split computation error: specific amounts don't sum to total",
			input: &transaction.CreateTransactionInput{
				GroupID:  "group-1",
				UserID:   "user-1",
				Amount:   3000,
				SplitWay: transaction.SplitSpecific,
				Splits: []transaction.SplitInput{
					{UserID: "user-1", Amount: 500},
					{UserID: "user-2", Amount: 500},
				},
			},
			setupMock: func(
				mockUsers *appmock.MockUserValidator,
				mockGroups *appmock.MockGroupValidator,
				mockTxns *appmock.MockTransactionRepo,
				mockLog *loggermock.MockLogger,
			) {
				mockUsers.EXPECT().GetByID(mock.Anything, "user-1").Return(nil)
				mockGroups.EXPECT().GetByID(mock.Anything, "group-1").Return(&app.GroupInfo{
					ID:      "group-1",
					Members: []string{"user-1", "user-2", "user-3"},
				}, nil)
			},
			wantErr:     true,
			errSentinel: apperr.ErrValidation,
		},
		{
			name: "repo create error",
			input: &transaction.CreateTransactionInput{
				GroupID:  "group-1",
				UserID:   "user-1",
				Amount:   3000,
				SplitWay: transaction.SplitEqual,
			},
			setupMock: func(
				mockUsers *appmock.MockUserValidator,
				mockGroups *appmock.MockGroupValidator,
				mockTxns *appmock.MockTransactionRepo,
				mockLog *loggermock.MockLogger,
			) {
				mockUsers.EXPECT().GetByID(mock.Anything, "user-1").Return(nil)
				mockGroups.EXPECT().GetByID(mock.Anything, "group-1").Return(&app.GroupInfo{
					ID:      "group-1",
					Members: []string{"user-1", "user-2", "user-3"},
				}, nil)
				mockTxns.EXPECT().Create(mock.Anything, mock.Anything).Return(errors.New("db connection failed"))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUsers := appmock.NewMockUserValidator(t)
			mockGroups := appmock.NewMockGroupValidator(t)
			mockTxns := appmock.NewMockTransactionRepo(t)
			mockLog := loggermock.NewMockLogger(t)

			tt.setupMock(mockUsers, mockGroups, mockTxns, mockLog)

			orch := app.NewOrchestrator(mockUsers, mockGroups, mockTxns, mockLog)

			txn, err := orch.CreateTransaction(context.Background(), tt.input)

			if tt.wantErr {
				require.Error(t, err)
				if tt.errSentinel != nil {
					assert.True(t, errors.Is(err, tt.errSentinel),
						"expected error wrapping %v, got: %v", tt.errSentinel, err)
				}
				assert.Nil(t, txn)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, txn)

			if tt.validate != nil {
				tt.validate(t, txn)
			}
		})
	}
}
