package repositories

import (
	"context"
	"errors"

	"github.com/muratakdere/expense-tracker/models"

	"gorm.io/gorm"
)

var ErrTransactionNotFound = errors.New("transaction not found")

type TransactionRepository interface {
	Create(ctx context.Context, transaction *models.Transaction) error
	Delete(ctx context.Context, transaction *models.Transaction) error
	FindAllByUserID(ctx context.Context, userID uint64) ([]models.Transaction, error)
	FindByIDAndUserID(ctx context.Context, id, userID uint64) (*models.Transaction, error)
	Update(ctx context.Context, transaction *models.Transaction) error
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

func (r *GormTransactionRepository) Delete(ctx context.Context, transaction *models.Transaction) error {
	return r.db.WithContext(ctx).Delete(transaction).Error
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

func (r *GormTransactionRepository) FindByIDAndUserID(ctx context.Context, id, userID uint64) (*models.Transaction, error) {
	var transaction models.Transaction

	err := r.db.WithContext(ctx).
		Where("id = ? AND user_id = ?", id, userID).
		First(&transaction).
		Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrTransactionNotFound
	}
	if err != nil {
		return nil, err
	}

	return &transaction, nil
}

func (r *GormTransactionRepository) Update(ctx context.Context, transaction *models.Transaction) error {
	return r.db.WithContext(ctx).Save(transaction).Error
}
