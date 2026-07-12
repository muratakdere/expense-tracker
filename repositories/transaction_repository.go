package repositories

import (
	"context"

	"github.com/muratakdere/expense-tracker/models"

	"gorm.io/gorm"
)

type TransactionRepository interface {
	Create(ctx context.Context, transaction *models.Transaction) error
	FindAllByUserID(ctx context.Context, userID uint64) ([]models.Transaction, error)
}

type GormTransactionRepository struct {
	db *gorm.DB
}

func NewTransactionRepository(db *gorm.DB) *GormTransactionRepository {
	return &GormTransactionRepository{db: db}
}

func (r *GormTransactionRepository) Create(ctx context.Context, transaction *models.Transaction) error {
	return r.db.WithContext(ctx).Create(transaction).Error
}

func (r *GormTransactionRepository) FindAllByUserID(ctx context.Context, userID uint64) ([]models.Transaction, error) {
	var transactions []models.Transaction

	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("date DESC").
		Order("created_at DESC").
		Find(&transactions).
		Error
	if err != nil {
		return nil, err
	}

	return transactions, nil
}
