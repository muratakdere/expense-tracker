package repositories

import (
	"context"
	"errors"
	"time"

	"github.com/muratakdere/expense-tracker/models"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

var ErrTransactionNotFound = errors.New("transaction not found")

type TransactionRepository interface {
	Create(ctx context.Context, transaction *models.Transaction) error
	Delete(ctx context.Context, transaction *models.Transaction) error
	FindByIDAndUserID(ctx context.Context, id, userID uint64) (*models.Transaction, error)
	List(ctx context.Context, filter TransactionListFilter) ([]models.Transaction, int64, error)
	Update(ctx context.Context, transaction *models.Transaction) error
}

type TransactionListFilter struct {
	UserID     uint64
	Type       *models.TransactionType
	CategoryID uint64
	StartDate  *time.Time
	EndDate    *time.Time
	MinAmount  *decimal.Decimal
	MaxAmount  *decimal.Decimal
	Limit      int
	Offset     int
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

func (r *GormTransactionRepository) List(ctx context.Context, filter TransactionListFilter) ([]models.Transaction, int64, error) {
	var transactions []models.Transaction
	var total int64

	countQuery := applyTransactionListFilter(r.db.WithContext(ctx).Model(&models.Transaction{}), filter)
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	dataQuery := applyTransactionListFilter(r.db.WithContext(ctx).Model(&models.Transaction{}), filter)
	err := dataQuery.
		Order("date DESC").
		Order("created_at DESC").
		Limit(filter.Limit).
		Offset(filter.Offset).
		Find(&transactions).
		Error
	if err != nil {
		return nil, 0, err
	}

	return transactions, total, nil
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

func applyTransactionListFilter(query *gorm.DB, filter TransactionListFilter) *gorm.DB {
	query = query.Where("user_id = ?", filter.UserID)

	if filter.Type != nil {
		query = query.Where("type = ?", *filter.Type)
	}
	if filter.CategoryID != 0 {
		query = query.Where("category_id = ?", filter.CategoryID)
	}
	if filter.StartDate != nil {
		query = query.Where("date >= ?", *filter.StartDate)
	}
	if filter.EndDate != nil {
		query = query.Where("date <= ?", *filter.EndDate)
	}
	if filter.MinAmount != nil {
		query = query.Where("amount >= ?", *filter.MinAmount)
	}
	if filter.MaxAmount != nil {
		query = query.Where("amount <= ?", *filter.MaxAmount)
	}

	return query
}
