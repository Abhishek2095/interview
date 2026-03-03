package splitstrategy

import (
	"fmt"

	"github.com/Abhishek2095/interview/internal/transaction"
)

// Input holds the data needed to compute splits.
type Input struct {
	Amount  int64
	PayerID string
	Members []string
	Splits  []SplitInput
}

// SplitInput represents a user-provided split entry.
type SplitInput struct {
	UserID  string
	Amount  int64
	Percent int64
}

// Strategy computes transaction splits from the given input.
type Strategy interface {
	Compute(input Input) ([]transaction.Split, error)
}

// Resolve returns the appropriate Strategy for the given SplitWay.
func Resolve(sw transaction.SplitWay) (Strategy, error) {
	switch sw {
	case transaction.SplitEqual:
		return EqualStrategy{}, nil
	case transaction.SplitSpecific:
		return SpecificStrategy{}, nil
	case transaction.SplitPercentage:
		return PercentageStrategy{}, nil
	default:
		return nil, fmt.Errorf("unknown split_way: %s", sw)
	}
}
