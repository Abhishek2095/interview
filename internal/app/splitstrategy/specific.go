package splitstrategy

import (
	"errors"
	"fmt"

	"github.com/Abhishek2095/interview/internal/transaction"
)

// SpecificStrategy uses user-provided amounts and validates that they sum to the total.
type SpecificStrategy struct{}

func (SpecificStrategy) Compute(input Input) ([]transaction.Split, error) {
	if len(input.Splits) == 0 {
		return nil, errors.New("splits are required for specific split_way")
	}

	memberSet := make(map[string]bool, len(input.Members))
	for _, m := range input.Members {
		memberSet[m] = true
	}

	var total int64
	for _, s := range input.Splits {
		if !memberSet[s.UserID] {
			return nil, fmt.Errorf("user %s is not a member of the group", s.UserID)
		}
		total += s.Amount
	}

	if total != input.Amount {
		return nil, fmt.Errorf("split amounts (%d) do not sum to transaction amount (%d)", total, input.Amount)
	}

	splits := make([]transaction.Split, 0, len(input.Splits)+1)

	// Credit split for payer.
	splits = append(splits, transaction.Split{
		UserID: input.PayerID,
		Amount: input.Amount,
		Type:   transaction.Credit,
	})

	// Debit splits from input.
	for _, s := range input.Splits {
		splits = append(splits, transaction.Split{
			UserID: s.UserID,
			Amount: s.Amount,
			Type:   transaction.Debit,
		})
	}

	return splits, nil
}
