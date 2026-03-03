package transaction

import (
	"context"
	"errors"

	"github.com/Abhishek2095/interview/internal/platform/apperr"
)

// CreateTransactionInput holds the data needed to create a transaction.
type CreateTransactionInput struct {
	GroupID  string
	UserID   string
	Amount   int64
	SplitWay SplitWay
	Splits   []SplitInput
}

// SplitInput represents a user-provided split entry.
type SplitInput struct {
	UserID  string
	Amount  int64
	Percent int64
}

// TransactionCreator creates a fully orchestrated transaction (with cross-domain validation and split computation).
type TransactionCreator interface {
	CreateTransaction(ctx context.Context, input *CreateTransactionInput) (*Transaction, error)
}

// TransactionService defines the business operations for transactions.
type TransactionService interface {
	Create(ctx context.Context, input *CreateTransactionInput) (*Transaction, error)
	List(ctx context.Context) ([]Transaction, error)
	GetByID(ctx context.Context, id string) (*Transaction, error)
	Update(ctx context.Context, id string, txn *Transaction) (*Transaction, error)
	Delete(ctx context.Context, id string) error
}

type service struct {
	repo    TransactionRepository
	creator TransactionCreator
}

// NewService creates a new TransactionService.
// The creator handles orchestrated creation (cross-domain validation + split computation).
func NewService(repo TransactionRepository, creator TransactionCreator) TransactionService {
	return &service{repo: repo, creator: creator}
}

func (s *service) Create(ctx context.Context, input *CreateTransactionInput) (*Transaction, error) {
	return s.creator.CreateTransaction(ctx, input)
}

func (s *service) List(ctx context.Context) ([]Transaction, error) {
	return s.repo.List(ctx)
}

func (s *service) GetByID(ctx context.Context, id string) (*Transaction, error) {
	txn, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, apperr.NewNotFound("transaction")
		}
		return nil, err
	}
	return txn, nil
}

func (s *service) Update(ctx context.Context, id string, txn *Transaction) (*Transaction, error) {
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, apperr.NewNotFound("transaction")
		}
		return nil, err
	}

	txn.ID = id
	txn.CreatedAt = existing.CreatedAt

	if err := s.repo.Update(ctx, txn); err != nil {
		return nil, err
	}
	return txn, nil
}

func (s *service) Delete(ctx context.Context, id string) error {
	_, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return apperr.NewNotFound("transaction")
		}
		return err
	}
	return s.repo.Delete(ctx, id)
}
