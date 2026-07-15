package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/muratakdere/expense-tracker/models"
	"github.com/muratakdere/expense-tracker/repositories"

	"github.com/shopspring/decimal"
)

type fakeDashboardRepository struct {
	totals         repositories.DashboardTotals
	recent         []models.Transaction
	byCategory     []repositories.DashboardCategoryExpense
	monthlySummary []repositories.DashboardMonthlySummary
	totalsCalled   bool
}

func (r *fakeDashboardRepository) GetTotals(ctx context.Context, userID uint64) (repositories.DashboardTotals, error) {
	r.totalsCalled = true
	return r.totals, nil
}

func (r *fakeDashboardRepository) GetRecentTransactions(ctx context.Context, userID uint64, limit int) ([]models.Transaction, error) {
	return r.recent, nil
}

func (r *fakeDashboardRepository) GetExpenseByCategory(ctx context.Context, userID uint64) ([]repositories.DashboardCategoryExpense, error) {
	return r.byCategory, nil
}

func (r *fakeDashboardRepository) GetMonthlySummary(ctx context.Context, userID uint64, limit int) ([]repositories.DashboardMonthlySummary, error) {
	return r.monthlySummary, nil
}

type fakeDashboardCache struct {
	dashboard DashboardResult
	found     bool
	setCalled bool
}

func (c *fakeDashboardCache) Get(ctx context.Context, userID uint64) (DashboardResult, bool, error) {
	return c.dashboard, c.found, nil
}

func (c *fakeDashboardCache) Set(ctx context.Context, userID uint64, dashboard DashboardResult, ttl time.Duration) error {
	c.setCalled = true
	return nil
}

func (c *fakeDashboardCache) Delete(ctx context.Context, userID uint64) error {
	return nil
}

func TestDashboardServiceGetRejectsMissingUserID(t *testing.T) {
	service := NewDashboardService(&fakeDashboardRepository{}, nil, 0)

	_, err := service.Get(t.Context(), 0)
	if !errors.Is(err, ErrInvalidDashboardInput) {
		t.Fatalf("error = %v, want %v", err, ErrInvalidDashboardInput)
	}
}

func TestDashboardServiceGetCalculatesNetValues(t *testing.T) {
	service := NewDashboardService(&fakeDashboardRepository{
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
	}, nil, 0)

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

func TestDashboardServiceGetReturnsCachedDashboard(t *testing.T) {
	repository := &fakeDashboardRepository{}
	cache := &fakeDashboardCache{
		found: true,
		dashboard: DashboardResult{
			TotalIncome:  decimal.RequireFromString("100.00"),
			TotalExpense: decimal.RequireFromString("40.00"),
			NetBalance:   decimal.RequireFromString("60.00"),
		},
	}
	service := NewDashboardService(repository, cache, time.Minute)

	got, err := service.Get(t.Context(), 12)
	if err != nil {
		t.Fatalf("error = %v, want nil", err)
	}
	if !got.NetBalance.Equal(decimal.RequireFromString("60.00")) {
		t.Fatalf("net balance = %s, want 60.00", got.NetBalance)
	}
	if repository.totalsCalled {
		t.Fatal("repository should not be called on cache hit")
	}
	if cache.setCalled {
		t.Fatal("cache set should not be called on cache hit")
	}
}
