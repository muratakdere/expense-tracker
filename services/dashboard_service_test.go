package services

import (
	"context"
	"errors"
	"testing"

	"github.com/muratakdere/expense-tracker/models"
	"github.com/muratakdere/expense-tracker/repositories"

	"github.com/shopspring/decimal"
)

type fakeDashboardRepository struct {
	totals         repositories.DashboardTotals
	recent         []models.Transaction
	byCategory     []repositories.DashboardCategoryExpense
	monthlySummary []repositories.DashboardMonthlySummary
}

func (r fakeDashboardRepository) GetTotals(ctx context.Context, userID uint64) (repositories.DashboardTotals, error) {
	return r.totals, nil
}

func (r fakeDashboardRepository) GetRecentTransactions(ctx context.Context, userID uint64, limit int) ([]models.Transaction, error) {
	return r.recent, nil
}

func (r fakeDashboardRepository) GetExpenseByCategory(ctx context.Context, userID uint64) ([]repositories.DashboardCategoryExpense, error) {
	return r.byCategory, nil
}

func (r fakeDashboardRepository) GetMonthlySummary(ctx context.Context, userID uint64, limit int) ([]repositories.DashboardMonthlySummary, error) {
	return r.monthlySummary, nil
}

func TestDashboardServiceGetRejectsMissingUserID(t *testing.T) {
	service := NewDashboardService(fakeDashboardRepository{})

	_, err := service.Get(t.Context(), 0)
	if !errors.Is(err, ErrInvalidDashboardInput) {
		t.Fatalf("error = %v, want %v", err, ErrInvalidDashboardInput)
	}
}

func TestDashboardServiceGetCalculatesNetValues(t *testing.T) {
	service := NewDashboardService(fakeDashboardRepository{
		totals: repositories.DashboardTotals{
			TotalIncome:  decimal.RequireFromString("5000.00"),
			TotalExpense: decimal.RequireFromString("1750.50"),
		},
		byCategory: []repositories.DashboardCategoryExpense{
			{
				CategoryID:   10,
				CategoryName: "Market",
				Total:        decimal.RequireFromString("750.25"),
			},
		},
		monthlySummary: []repositories.DashboardMonthlySummary{
			{
				Month:   "2026-07",
				Income:  decimal.RequireFromString("3000.00"),
				Expense: decimal.RequireFromString("1200.00"),
			},
		},
	})

	got, err := service.Get(t.Context(), 12)
	if err != nil {
		t.Fatalf("error = %v, want nil", err)
	}

	if !got.NetBalance.Equal(decimal.RequireFromString("3249.50")) {
		t.Fatalf("net balance = %s, want 3249.50", got.NetBalance)
	}
	if len(got.ExpenseByCategory) != 1 || !got.ExpenseByCategory[0].Total.Equal(decimal.RequireFromString("750.25")) {
		t.Fatalf("expense by category = %+v", got.ExpenseByCategory)
	}
	if len(got.MonthlySummary) != 1 || !got.MonthlySummary[0].Net.Equal(decimal.RequireFromString("1800.00")) {
		t.Fatalf("monthly summary = %+v", got.MonthlySummary)
	}
}
