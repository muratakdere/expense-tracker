package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/muratakdere/expense-tracker/models"
	"github.com/muratakdere/expense-tracker/repositories"

	"github.com/shopspring/decimal"
)

var ErrInvalidDashboardInput = errors.New("invalid dashboard input")

const (
	defaultRecentTransactionsLimit = 5
	defaultMonthlySummaryLimit     = 12
)

type DashboardResult struct {
	TotalIncome        decimal.Decimal
	TotalExpense       decimal.Decimal
	NetBalance         decimal.Decimal
	RecentTransactions []models.Transaction
	ExpenseByCategory  []DashboardCategoryExpenseResult
	MonthlySummary     []DashboardMonthlySummaryResult
}

type DashboardCategoryExpenseResult struct {
	CategoryID   uint64
	CategoryName string
	Total        decimal.Decimal
}

type DashboardMonthlySummaryResult struct {
	Month   string
	Income  decimal.Decimal
	Expense decimal.Decimal
	Net     decimal.Decimal
}

type DashboardService struct {
	dashboardRepository repositories.DashboardRepository
}

func NewDashboardService(dashboardRepository repositories.DashboardRepository) *DashboardService {
	return &DashboardService{dashboardRepository: dashboardRepository}
}

func (s *DashboardService) Get(ctx context.Context, userID uint64) (DashboardResult, error) {
	if userID == 0 {
		return DashboardResult{}, fmt.Errorf("%w: user id is required", ErrInvalidDashboardInput)
	}

	totals, err := s.dashboardRepository.GetTotals(ctx, userID)
	if err != nil {
		return DashboardResult{}, fmt.Errorf("get dashboard totals: %w", err)
	}

	recentTransactions, err := s.dashboardRepository.GetRecentTransactions(ctx, userID, defaultRecentTransactionsLimit)
	if err != nil {
		return DashboardResult{}, fmt.Errorf("get recent transactions: %w", err)
	}

	expenseByCategory, err := s.dashboardRepository.GetExpenseByCategory(ctx, userID)
	if err != nil {
		return DashboardResult{}, fmt.Errorf("get expense by category: %w", err)
	}

	monthlySummary, err := s.dashboardRepository.GetMonthlySummary(ctx, userID, defaultMonthlySummaryLimit)
	if err != nil {
		return DashboardResult{}, fmt.Errorf("get monthly summary: %w", err)
	}

	return DashboardResult{
		TotalIncome:        totals.TotalIncome,
		TotalExpense:       totals.TotalExpense,
		NetBalance:         totals.TotalIncome.Sub(totals.TotalExpense),
		RecentTransactions: recentTransactions,
		ExpenseByCategory:  newDashboardCategoryExpenseResults(expenseByCategory),
		MonthlySummary:     newDashboardMonthlySummaryResults(monthlySummary),
	}, nil
}

func newDashboardCategoryExpenseResults(items []repositories.DashboardCategoryExpense) []DashboardCategoryExpenseResult {
	results := make([]DashboardCategoryExpenseResult, 0, len(items))

	for _, item := range items {
		results = append(results, DashboardCategoryExpenseResult{
			CategoryID:   item.CategoryID,
			CategoryName: item.CategoryName,
			Total:        item.Total,
		})
	}

	return results
}

func newDashboardMonthlySummaryResults(items []repositories.DashboardMonthlySummary) []DashboardMonthlySummaryResult {
	results := make([]DashboardMonthlySummaryResult, 0, len(items))

	for _, item := range items {
		results = append(results, DashboardMonthlySummaryResult{
			Month:   item.Month,
			Income:  item.Income,
			Expense: item.Expense,
			Net:     item.Income.Sub(item.Expense),
		})
	}

	return results
}
