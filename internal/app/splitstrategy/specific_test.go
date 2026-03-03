package splitstrategy

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Abhishek2095/interview/internal/transaction"
)

func TestSpecificStrategy_Compute(t *testing.T) {
	tests := []struct {
		name     string
		input    Input
		wantErr  bool
		errMsg   string
		validate func(t *testing.T, splits []transaction.Split)
	}{
		{
			name: "success: amounts sum to total",
			input: Input{
				Amount:  3000,
				PayerID: "user-1",
				Members: []string{"user-1", "user-2", "user-3"},
				Splits: []SplitInput{
					{UserID: "user-1", Amount: 1000},
					{UserID: "user-2", Amount: 800},
					{UserID: "user-3", Amount: 1200},
				},
			},
			wantErr: false,
			validate: func(t *testing.T, splits []transaction.Split) {
				require.Len(t, splits, 4) // 1 credit + 3 debits

				// Credit split for payer
				assert.Equal(t, "user-1", splits[0].UserID)
				assert.Equal(t, int64(3000), splits[0].Amount)
				assert.Equal(t, transaction.Credit, splits[0].Type)

				// Debit splits match input
				assert.Equal(t, "user-1", splits[1].UserID)
				assert.Equal(t, int64(1000), splits[1].Amount)
				assert.Equal(t, transaction.Debit, splits[1].Type)

				assert.Equal(t, "user-2", splits[2].UserID)
				assert.Equal(t, int64(800), splits[2].Amount)
				assert.Equal(t, transaction.Debit, splits[2].Type)

				assert.Equal(t, "user-3", splits[3].UserID)
				assert.Equal(t, int64(1200), splits[3].Amount)
				assert.Equal(t, transaction.Debit, splits[3].Type)

				// Verify debit amounts sum to total
				var debitSum int64
				for _, s := range splits[1:] {
					debitSum += s.Amount
				}
				assert.Equal(t, int64(3000), debitSum)
			},
		},
		{
			name: "error: empty splits",
			input: Input{
				Amount:  3000,
				PayerID: "user-1",
				Members: []string{"user-1", "user-2", "user-3"},
				Splits:  []SplitInput{},
			},
			wantErr: true,
			errMsg:  "splits are required for specific split_way",
		},
		{
			name: "error: user not a group member",
			input: Input{
				Amount:  3000,
				PayerID: "user-1",
				Members: []string{"user-1", "user-2"},
				Splits: []SplitInput{
					{UserID: "user-1", Amount: 1000},
					{UserID: "user-999", Amount: 2000},
				},
			},
			wantErr: true,
			errMsg:  "user user-999 is not a member of the group",
		},
		{
			name: "error: amounts don't sum to total",
			input: Input{
				Amount:  3000,
				PayerID: "user-1",
				Members: []string{"user-1", "user-2", "user-3"},
				Splits: []SplitInput{
					{UserID: "user-1", Amount: 500},
					{UserID: "user-2", Amount: 500},
					{UserID: "user-3", Amount: 500},
				},
			},
			wantErr: true,
			errMsg:  "split amounts (1500) do not sum to transaction amount (3000)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			strategy := SpecificStrategy{}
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
