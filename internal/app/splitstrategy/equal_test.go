package splitstrategy

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Abhishek2095/interview/internal/transaction"
)

func TestEqualStrategy_Compute(t *testing.T) {
	tests := []struct {
		name     string
		input    Input
		wantErr  bool
		errMsg   string
		validate func(t *testing.T, splits []transaction.Split)
	}{
		{
			name: "3 members, amount divisible equally",
			input: Input{
				Amount:  3000,
				PayerID: "user-1",
				Members: []string{"user-1", "user-2", "user-3"},
			},
			wantErr: false,
			validate: func(t *testing.T, splits []transaction.Split) {
				require.Len(t, splits, 4) // 1 credit + 3 debits

				// Credit split for payer with full amount
				assert.Equal(t, "user-1", splits[0].UserID)
				assert.Equal(t, int64(3000), splits[0].Amount)
				assert.Equal(t, transaction.Credit, splits[0].Type)

				// Each debit should be exactly 1000
				for i, memberID := range []string{"user-1", "user-2", "user-3"} {
					assert.Equal(t, memberID, splits[i+1].UserID)
					assert.Equal(t, int64(1000), splits[i+1].Amount)
					assert.Equal(t, transaction.Debit, splits[i+1].Type)
				}

				// Verify amounts sum to total
				var debitSum int64
				for _, s := range splits[1:] {
					debitSum += s.Amount
				}
				assert.Equal(t, int64(3000), debitSum)
			},
		},
		{
			name: "3 members, amount with remainder distributed to first members",
			input: Input{
				Amount:  100,
				PayerID: "user-1",
				Members: []string{"user-1", "user-2", "user-3"},
			},
			wantErr: false,
			validate: func(t *testing.T, splits []transaction.Split) {
				require.Len(t, splits, 4) // 1 credit + 3 debits

				// Credit split for payer
				assert.Equal(t, "user-1", splits[0].UserID)
				assert.Equal(t, int64(100), splits[0].Amount)
				assert.Equal(t, transaction.Credit, splits[0].Type)

				// 100 / 3 = 33, remainder = 1
				// First member gets 33+1=34, rest get 33
				assert.Equal(t, int64(34), splits[1].Amount) // user-1 gets remainder
				assert.Equal(t, int64(33), splits[2].Amount) // user-2
				assert.Equal(t, int64(33), splits[3].Amount) // user-3

				// Verify amounts sum to total
				var debitSum int64
				for _, s := range splits[1:] {
					debitSum += s.Amount
				}
				assert.Equal(t, int64(100), debitSum)
			},
		},
		{
			name: "1 member gets the full amount",
			input: Input{
				Amount:  5000,
				PayerID: "user-1",
				Members: []string{"user-1"},
			},
			wantErr: false,
			validate: func(t *testing.T, splits []transaction.Split) {
				require.Len(t, splits, 2) // 1 credit + 1 debit

				assert.Equal(t, "user-1", splits[0].UserID)
				assert.Equal(t, int64(5000), splits[0].Amount)
				assert.Equal(t, transaction.Credit, splits[0].Type)

				assert.Equal(t, "user-1", splits[1].UserID)
				assert.Equal(t, int64(5000), splits[1].Amount)
				assert.Equal(t, transaction.Debit, splits[1].Type)
			},
		},
		{
			name: "0 members returns error",
			input: Input{
				Amount:  1000,
				PayerID: "user-1",
				Members: []string{},
			},
			wantErr: true,
			errMsg:  "group has no members",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			strategy := EqualStrategy{}
			splits, err := strategy.Compute(tt.input)

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
				assert.Nil(t, splits)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, splits)

			if tt.validate != nil {
				tt.validate(t, splits)
			}
		})
	}
}
