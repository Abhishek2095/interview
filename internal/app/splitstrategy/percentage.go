package splitstrategy

import (
	"errors"
	"fmt"

	"github.com/Abhishek2095/interview/internal/transaction"
)

const percentTotal = 100

// PercentageStrategy uses user-provided percentages (must sum to 100)
// and computes amounts, assigning rounding remainder to the last split.
type PercentageStrategy struct{}

func (PercentageStrategy) Compute(input Input) ([]transaction.Split, error) {
	if len(input.Splits) == 0 {
		return nil, errors.New("splits are required for percentage split_way")
	}

	memberSet := make(map[string]bool, len(input.Members))
	for _, m := range input.Members {
		memberSet[m] = true
	}

	var totalPercent int64
	for _, s := range input.Splits {
		if !memberSet[s.UserID] {
			return nil, fmt.Errorf("user %s is not a member of the group", s.UserID)
		}
		totalPercent += s.Percent
	}

	if totalPercent != percentTotal {
		return nil, fmt.Errorf("percentages (%d) do not sum to 100", totalPercent)
	}

	splits := make([]transaction.Split, 0, len(input.Splits)+1)

	// Credit split for payer.
	splits = append(splits, transaction.Split{
		UserID: input.PayerID,
		Amount: input.Amount,
		Type:   transaction.Credit,
	})

	// Compute debit amounts from percentages.
	var allocated int64
	for i, s := range input.Splits {
		var debitAmount int64
		if i == len(input.Splits)-1 {
			// Last split gets the remainder to avoid rounding errors.
			debitAmount = input.Amount - allocated
		} else {
			debitAmount = input.Amount * s.Percent / percentTotal
			allocated += debitAmount
		}
		splits = append(splits, transaction.Split{
			UserID: s.UserID,
			Amount: debitAmount,
			Type:   transaction.Debit,
		})
	}

	return splits, nil
}
