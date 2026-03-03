package splitstrategy

import (
	"errors"

	"github.com/Abhishek2095/interview/internal/transaction"
)

// EqualStrategy splits the amount equally among all group members,
// distributing any remainder to the first members.
type EqualStrategy struct{}

func (EqualStrategy) Compute(input Input) ([]transaction.Split, error) {
	n := int64(len(input.Members))
	if n == 0 {
		return nil, errors.New("group has no members")
	}

	share := input.Amount / n
	remainder := input.Amount % n

	splits := make([]transaction.Split, 0, len(input.Members)+1)

	// Credit split for payer (they paid the full amount).
	splits = append(splits, transaction.Split{
		UserID: input.PayerID,
		Amount: input.Amount,
		Type:   transaction.Credit,
	})

	// Debit splits for all members.
	for i, memberID := range input.Members {
		debitAmount := share
		if int64(i) < remainder {
			debitAmount++
		}
		splits = append(splits, transaction.Split{
			UserID: memberID,
			Amount: debitAmount,
			Type:   transaction.Debit,
		})
	}

	return splits, nil
}
