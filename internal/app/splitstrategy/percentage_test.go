package splitstrategy

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Abhishek2095/interview/internal/transaction"
)

func TestPercentageStrategy_Compute(t *testing.T) {
	tests := []struct {
		name     string
		input    Input
		wantErr  bool
		errMsg   string
		validate func(t *testing.T, splits []transaction.Split)
	}{
		{
			name: "success: percentages sum to 100",
			input: Input{
				Amount:  10000,
				PayerID: "user-1",
				Members: []string{"user-1", "user-2", "user-3"},
				Splits: []SplitInput{
					{UserID: "user-1", Percent: 50},
					{UserID: "user-2", Percent: 30},
					{UserID: "user-3", Percent: 20},
				},
			},
			wantErr: false,
			validate: func(t *testing.T, splits []transaction.Split) {
				require.Len(t, splits, 4) // 1 credit + 3 debits

				// Credit split for payer
				assert.Equal(t, "user-1", splits[0].UserID)
				assert.Equal(t, int64(10000), splits[0].Amount)
				assert.Equal(t, transaction.Credit, splits[0].Type)

				// Debit splits: 50% of 10000 = 5000, 30% = 3000, 20% = 2000
				assert.Equal(t, "user-1", splits[1].UserID)
				assert.Equal(t, int64(5000), splits[1].Amount)
				assert.Equal(t, transaction.Debit, splits[1].Type)

				assert.Equal(t, "user-2", splits[2].UserID)
				assert.Equal(t, int64(3000), splits[2].Amount)
				assert.Equal(t, transaction.Debit, splits[2].Type)

				assert.Equal(t, "user-3", splits[3].UserID)
				assert.Equal(t, int64(2000), splits[3].Amount)
				assert.Equal(t, transaction.Debit, splits[3].Type)

				// Verify debit amounts sum to total
				var debitSum int64
				for _, s := range splits[1:] {
					debitSum += s.Amount
				}
				assert.Equal(t, int64(10000), debitSum)
			},
		},
		{
			name: "success with rounding: 33%, 33%, 34% of 100 — last gets remainder",
			input: Input{
				Amount:  100,
				PayerID: "user-1",
				Members: []string{"user-1", "user-2", "user-3"},
				Splits: []SplitInput{
					{UserID: "user-1", Percent: 33},
					{UserID: "user-2", Percent: 33},
					{UserID: "user-3", Percent: 34},
				},
			},
			wantErr: false,
			validate: func(t *testing.T, splits []transaction.Split) {
				require.Len(t, splits, 4) // 1 credit + 3 debits

				// Credit split for payer
				assert.Equal(t, "user-1", splits[0].UserID)
				assert.Equal(t, int64(100), splits[0].Amount)
				assert.Equal(t, transaction.Credit, splits[0].Type)

				// 33% of 100 = 33, 33% of 100 = 33, last gets 100 - 33 - 33 = 34
				assert.Equal(t, int64(33), splits[1].Amount)
				assert.Equal(t, transaction.Debit, splits[1].Type)

				assert.Equal(t, int64(33), splits[2].Amount)
				assert.Equal(t, transaction.Debit, splits[2].Type)

				assert.Equal(t, int64(34), splits[3].Amount)
				assert.Equal(t, transaction.Debit, splits[3].Type)

				// Verify debit amounts sum to total
				var debitSum int64
				for _, s := range splits[1:] {
					debitSum += s.Amount
				}
				assert.Equal(t, int64(100), debitSum)
			},
		},
		{
			name: "error: empty splits",
			input: Input{
				Amount:  1000,
				PayerID: "user-1",
				Members: []string{"user-1", "user-2"},
				Splits:  []SplitInput{},
			},
			wantErr: true,
			errMsg:  "splits are required for percentage split_way",
		},
		{
			name: "error: user not a group member",
			input: Input{
				Amount:  1000,
				PayerID: "user-1",
				Members: []string{"user-1", "user-2"},
				Splits: []SplitInput{
					{UserID: "user-1", Percent: 50},
					{UserID: "user-999", Percent: 50},
				},
			},
			wantErr: true,
			errMsg:  "user user-999 is not a member of the group",
		},
		{
			name: "error: percentages don't sum to 100",
			input: Input{
				Amount:  1000,
				PayerID: "user-1",
				Members: []string{"user-1", "user-2", "user-3"},
				Splits: []SplitInput{
					{UserID: "user-1", Percent: 30},
					{UserID: "user-2", Percent: 30},
					{UserID: "user-3", Percent: 30},
				},
			},
			wantErr: true,
			errMsg:  "percentages (90) do not sum to 100",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			strategy := PercentageStrategy{}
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
