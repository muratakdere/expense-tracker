package services

import (
	"context"
	"errors"
	"fmt"
	"time"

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

type DashboardCache interface {
	Get(ctx context.Context, userID uint64) (DashboardResult, bool, error)
	Set(ctx context.Context, userID uint64, dashboard DashboardResult, ttl time.Duration) error
	Delete(ctx context.Context, userID uint64) error
}

type DashboardService struct {
	dashboardRepository repositories.DashboardRepository
	dashboardCache      DashboardCache
	dashboardCacheTTL   time.Duration
}

func NewDashboardService(dashboardRepository repositories.DashboardRepository, dashboardCache DashboardCache, dashboardCacheTTL time.Duration) *DashboardService {
	return &DashboardService{
		dashboardRepository: dashboardRepository,
		dashboardCache:      dashboardCache,
		dashboardCacheTTL:   dashboardCacheTTL,
	}
}

func (s *DashboardService) Get(ctx context.Context, userID uint64) (DashboardResult, error) {
	if userID == 0 {
		return DashboardResult{}, fmt.Errorf("%w: user id is required", ErrInvalidDashboardInput)
	}

	if s.dashboardCache != nil {
		dashboard, found, err := s.dashboardCache.Get(ctx, userID)
		if err == nil && found {
			return dashboard, nil
		}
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

	dashboard := DashboardResult{
		TotalIncome:        totals.TotalIncome,
		TotalExpense:       totals.TotalExpense,
		NetBalance:         totals.TotalIncome.Sub(totals.TotalExpense),
		RecentTransactions: recentTransactions,
		ExpenseByCategory:  newDashboardCategoryExpenseResults(expenseByCategory),
		MonthlySummary:     newDashboardMonthlySummaryResults(monthlySummary),
	}

	if s.dashboardCache != nil {
		_ = s.dashboardCache.Set(ctx, userID, dashboard, s.dashboardCacheTTL)
	}

	return dashboard, nil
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
