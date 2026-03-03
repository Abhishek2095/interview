package app

import (
	"context"
	"fmt"

	"github.com/go-playground/validator/v10"

	"github.com/Abhishek2095/interview/internal/app/splitstrategy"
	"github.com/Abhishek2095/interview/internal/platform/apperr"
	"github.com/Abhishek2095/interview/internal/transaction"
	"github.com/Abhishek2095/interview/pkg/logger"
)

var validate = validator.New()

// UserValidator checks if a user exists.
type UserValidator interface {
	GetByID(ctx context.Context, id string) error
}

// GroupInfo holds group data needed for validation.
type GroupInfo struct {
	ID      string
	Members []string
}

// GroupValidator checks if a group exists and returns its members.
type GroupValidator interface {
	GetByID(ctx context.Context, id string) (*GroupInfo, error)
}

// TransactionRepo creates a transaction with its splits in the database.
type TransactionRepo interface {
	Create(ctx context.Context, txn *transaction.Transaction) error
}

// createInput mirrors transaction.CreateTransactionInput for validation.
type createInput struct {
	GroupID  string               `validate:"required"`
	UserID   string               `validate:"required"`
	Amount   int64                `validate:"required,gt=0"`
	SplitWay transaction.SplitWay `validate:"required,oneof=equal specific percentage"`
}

// Orchestrator coordinates transaction creation with cross-domain validation.
// It implements transaction.TransactionCreator.
type Orchestrator struct {
	users  UserValidator
	groups GroupValidator
	txns   TransactionRepo
	log    logger.Logger
}

func NewOrchestrator(
	users UserValidator,
	groups GroupValidator,
	txns TransactionRepo,
	log logger.Logger,
) *Orchestrator {
	return &Orchestrator{
		users:  users,
		groups: groups,
		txns:   txns,
		log:    log,
	}
}

// CreateTransaction performs cross-domain validation and creates the transaction.
// It implements transaction.TransactionCreator.
func (o *Orchestrator) CreateTransaction(ctx context.Context, input *transaction.CreateTransactionInput) (*transaction.Transaction, error) {
	// Validate input fields.
	ci := createInput{
		GroupID:  input.GroupID,
		UserID:   input.UserID,
		Amount:   input.Amount,
		SplitWay: input.SplitWay,
	}
	if err := validate.Struct(ci); err != nil {
		return nil, apperr.NewValidation(err.Error())
	}

	// 1. Validate creator user exists.
	if err := o.users.GetByID(ctx, input.UserID); err != nil {
		return nil, apperr.NewValidation(fmt.Sprintf("user %s not found", input.UserID))
	}

	// 2. Validate group exists and get members.
	groupInfo, err := o.groups.GetByID(ctx, input.GroupID)
	if err != nil {
		return nil, apperr.NewValidation(fmt.Sprintf("group %s not found", input.GroupID))
	}

	// 3. Validate creator is a member of the group.
	memberSet := make(map[string]bool, len(groupInfo.Members))
	for _, m := range groupInfo.Members {
		memberSet[m] = true
	}
	if !memberSet[input.UserID] {
		return nil, apperr.NewValidation("user is not a member of the group")
	}

	// 4. Resolve split strategy and compute splits.
	strategy, err := splitstrategy.Resolve(input.SplitWay)
	if err != nil {
		return nil, apperr.NewValidation(err.Error())
	}

	splitInputs := make([]splitstrategy.SplitInput, len(input.Splits))
	for i, s := range input.Splits {
		splitInputs[i] = splitstrategy.SplitInput(s)
	}

	splits, err := strategy.Compute(splitstrategy.Input{
		Amount:  input.Amount,
		PayerID: input.UserID,
		Members: groupInfo.Members,
		Splits:  splitInputs,
	})
	if err != nil {
		return nil, apperr.NewValidation(err.Error())
	}

	// 5. Create transaction + splits.
	txn := &transaction.Transaction{
		GroupID:  input.GroupID,
		UserID:   input.UserID,
		Amount:   input.Amount,
		SplitWay: input.SplitWay,
		Splits:   splits,
	}

	if err := o.txns.Create(ctx, txn); err != nil {
		return nil, err
	}

	return txn, nil
}
