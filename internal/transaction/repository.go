package transaction

import (
	"context"

	"gorm.io/gorm"
)

// ErrNotFound is returned when a transaction is not found.
var ErrNotFound = gorm.ErrRecordNotFound

type TransactionRepository interface {
	Create(ctx context.Context, txn *Transaction) error
	GetByID(ctx context.Context, id string) (*Transaction, error)
	List(ctx context.Context) ([]Transaction, error)
	Update(ctx context.Context, txn *Transaction) error
	Delete(ctx context.Context, id string) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) TransactionRepository {
	return &repository{db: db}
}

func (r *repository) Create(ctx context.Context, txn *Transaction) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return tx.Create(txn).Error
	})
}

func (r *repository) GetByID(ctx context.Context, id string) (*Transaction, error) {
	var txn Transaction
	if err := r.db.WithContext(ctx).Preload("Splits").First(&txn, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &txn, nil
}

func (r *repository) List(ctx context.Context) ([]Transaction, error) {
	var txns []Transaction
	if err := r.db.WithContext(ctx).Preload("Splits").Find(&txns).Error; err != nil {
		return nil, err
	}
	return txns, nil
}

func (r *repository) Update(ctx context.Context, txn *Transaction) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("transaction_id = ?", txn.ID).Delete(&Split{}).Error; err != nil {
			return err
		}
		return tx.Save(txn).Error
	})
}

func (r *repository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("transaction_id = ?", id).Delete(&Split{}).Error; err != nil {
			return err
		}
		return tx.Delete(&Transaction{}, "id = ?", id).Error
	})
}
