package repositories

import (
	"context"

	"github.com/muratakdere/expense-tracker/models"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type DashboardTotals struct {
	TotalIncome  decimal.Decimal
	TotalExpense decimal.Decimal
}

type DashboardCategoryExpense struct {
	CategoryID   uint64
	CategoryName string
	Total        decimal.Decimal
}

type DashboardMonthlySummary struct {
	Month   string
	Income  decimal.Decimal
	Expense decimal.Decimal
}

type DashboardRepository interface {
	GetTotals(ctx context.Context, userID uint64) (DashboardTotals, error)
	GetRecentTransactions(ctx context.Context, userID uint64, limit int) ([]models.Transaction, error)
	GetExpenseByCategory(ctx context.Context, userID uint64) ([]DashboardCategoryExpense, error)
	GetMonthlySummary(ctx context.Context, userID uint64, limit int) ([]DashboardMonthlySummary, error)
}

type GormDashboardRepository struct {
	db *gorm.DB
}

func NewDashboardRepository(db *gorm.DB) *GormDashboardRepository {
	return &GormDashboardRepository{db: db}
}

func (r *GormDashboardRepository) GetTotals(ctx context.Context, userID uint64) (DashboardTotals, error) {
	var totals DashboardTotals

	err := r.db.WithContext(ctx).
		Model(&models.Transaction{}).
		Select(`
			COALESCE(SUM(CASE WHEN type = ? THEN amount ELSE 0 END), 0) AS total_income,
			COALESCE(SUM(CASE WHEN type = ? THEN amount ELSE 0 END), 0) AS total_expense
		`, models.TransactionTypeIncome, models.TransactionTypeExpense).
		Where("user_id = ?", userID).
		Scan(&totals).
		Error
	if err != nil {
		return DashboardTotals{}, err
	}

	return totals, nil
}

func (r *GormDashboardRepository) GetRecentTransactions(ctx context.Context, userID uint64, limit int) ([]models.Transaction, error) {
	var transactions []models.Transaction

	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("date DESC").
		Order("created_at DESC").
		Limit(limit).
		Find(&transactions).
		Error
	if err != nil {
		return nil, err
	}

	return transactions, nil
}

func (r *GormDashboardRepository) GetExpenseByCategory(ctx context.Context, userID uint64) ([]DashboardCategoryExpense, error) {
	var items []DashboardCategoryExpense

	err := r.db.WithContext(ctx).
		Model(&models.Transaction{}).
		Select(`
			transactions.category_id AS category_id,
			categories.name AS category_name,
			COALESCE(SUM(transactions.amount), 0) AS total
		`).
		Joins("JOIN categories ON categories.id = transactions.category_id").
		Where("transactions.user_id = ? AND transactions.type = ?", userID, models.TransactionTypeExpense).
		Group("transactions.category_id, categories.name").
		Order("total DESC").
		Scan(&items).
		Error
	if err != nil {
		return nil, err
	}

	return items, nil
}

func (r *GormDashboardRepository) GetMonthlySummary(ctx context.Context, userID uint64, limit int) ([]DashboardMonthlySummary, error) {
	var items []DashboardMonthlySummary

	err := r.db.WithContext(ctx).
		Model(&models.Transaction{}).
		Select(`
			TO_CHAR(DATE_TRUNC('month', date), 'YYYY-MM') AS month,
			COALESCE(SUM(CASE WHEN type = ? THEN amount ELSE 0 END), 0) AS income,
			COALESCE(SUM(CASE WHEN type = ? THEN amount ELSE 0 END), 0) AS expense
		`, models.TransactionTypeIncome, models.TransactionTypeExpense).
		Where("user_id = ?", userID).
		Group("DATE_TRUNC('month', date)").
		Order("DATE_TRUNC('month', date) DESC").
		Limit(limit).
		Scan(&items).
		Error
	if err != nil {
		return nil, err
	}

	return items, nil
}
