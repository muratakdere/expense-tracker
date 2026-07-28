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

type fakeTransactionRepository struct {
	transactions []models.Transaction
	nextID       uint64
}

func newFakeTransactionRepository(transactions ...models.Transaction) *fakeTransactionRepository {
	repository := &fakeTransactionRepository{
		transactions: make([]models.Transaction, 0, len(transactions)),
		nextID:       1,
	}

	for _, transaction := range transactions {
		if transaction.ID == 0 {
			transaction.ID = repository.nextID
			repository.nextID++
		}
		if transaction.ID >= repository.nextID {
			repository.nextID = transaction.ID + 1
		}

		repository.transactions = append(repository.transactions, transaction)
	}

	return repository
}

func (r *fakeTransactionRepository) Create(ctx context.Context, transaction *models.Transaction) error {
	transaction.ID = r.nextID
	r.nextID++

	r.transactions = append(r.transactions, *transaction)

	return nil
}

func (r *fakeTransactionRepository) Delete(ctx context.Context, transaction *models.Transaction) error {
	for index, existingTransaction := range r.transactions {
		if existingTransaction.ID == transaction.ID {
			r.transactions = append(r.transactions[:index], r.transactions[index+1:]...)
			return nil
		}
	}

	return repositories.ErrTransactionNotFound
}

func (r *fakeTransactionRepository) FindByIDAndUserID(ctx context.Context, id, userID uint64) (*models.Transaction, error) {
	for index := range r.transactions {
		transaction := &r.transactions[index]
		if transaction.ID == id && transaction.UserID == userID {
			return transaction, nil
		}
	}

	return nil, repositories.ErrTransactionNotFound
}

func (r *fakeTransactionRepository) List(ctx context.Context, filter repositories.TransactionListFilter) ([]models.Transaction, int64, error) {
	transactions := make([]models.Transaction, 0)

	for _, transaction := range r.transactions {
		if transaction.UserID != filter.UserID {
			continue
		}
		if filter.Type != nil && transaction.Type != *filter.Type {
			continue
		}
		if filter.CategoryID != 0 && transaction.CategoryID != filter.CategoryID {
			continue
		}
		if filter.StartDate != nil && transaction.Date.Before(*filter.StartDate) {
			continue
		}
		if filter.EndDate != nil && transaction.Date.After(*filter.EndDate) {
			continue
		}
		if filter.MinAmount != nil && transaction.Amount.LessThan(*filter.MinAmount) {
			continue
		}
		if filter.MaxAmount != nil && transaction.Amount.GreaterThan(*filter.MaxAmount) {
			continue
		}

		transactions = append(transactions, transaction)
	}

	total := int64(len(transactions))
	start := filter.Offset
	if start > len(transactions) {
		return []models.Transaction{}, total, nil
	}

	end := start + filter.Limit
	if end > len(transactions) {
		end = len(transactions)
	}

	return transactions[start:end], total, nil
}

func (r *fakeTransactionRepository) Update(ctx context.Context, transaction *models.Transaction) error {
	for index, existingTransaction := range r.transactions {
		if existingTransaction.ID == transaction.ID {
			r.transactions[index] = *transaction
			return nil
		}
	}

	return repositories.ErrTransactionNotFound
}

type fakeTransactionDashboardCache struct {
	deletedUserIDs []uint64
}

func (c *fakeTransactionDashboardCache) Get(ctx context.Context, userID uint64) (DashboardResult, bool, error) {
	return DashboardResult{}, false, nil
}

func (c *fakeTransactionDashboardCache) Set(ctx context.Context, userID uint64, dashboard DashboardResult, ttl time.Duration) error {
	return nil
}

func (c *fakeTransactionDashboardCache) Delete(ctx context.Context, userID uint64) error {
	c.deletedUserIDs = append(c.deletedUserIDs, userID)
	return nil
}

func TestTransactionService_Create(t *testing.T) {
	tests := []struct {
		name               string
		existingCategories []models.Category
		input              CreateTransactionInput
		wantTransaction    *models.Transaction
		wantErr            error
		wantCacheDeleted   bool
	}{
		{
			name: "creates valid expense transaction and invalidates dashboard cache",
			existingCategories: []models.Category{
				{
					BaseModel: models.BaseModel{ID: 1},
					UserID:    1,
					Name:      "Food",
					Type:      models.TransactionTypeExpense,
				},
			},
			input: CreateTransactionInput{
				UserID:      1,
				CategoryID:  1,
				Amount:      "150.50",
				Description: "  Market alışverişi  ",
				Date:        "2026-07-28",
				Type:        " EXPENSE ",
			},
			wantTransaction: &models.Transaction{
				UserID:      1,
				CategoryID:  1,
				Amount:      decimal.RequireFromString("150.50"),
				Description: "Market alışverişi",
				Date:        mustDate(t, "2026-07-28"),
				Type:        models.TransactionTypeExpense,
			},
			wantCacheDeleted: true,
		},
		{
			name: "creates valid income transaction",
			existingCategories: []models.Category{
				{
					BaseModel: models.BaseModel{ID: 2},
					UserID:    1,
					Name:      "Salary",
					Type:      models.TransactionTypeIncome,
				},
			},
			input: CreateTransactionInput{
				UserID:      1,
				CategoryID:  2,
				Amount:      "10000.00",
				Description: "Maaş",
				Date:        "2026-07-28",
				Type:        "income",
			},
			wantTransaction: &models.Transaction{
				UserID:      1,
				CategoryID:  2,
				Amount:      decimal.RequireFromString("10000.00"),
				Description: "Maaş",
				Date:        mustDate(t, "2026-07-28"),
				Type:        models.TransactionTypeIncome,
			},
			wantCacheDeleted: true,
		},
		{
			name: "rejects missing user id",
			input: CreateTransactionInput{
				UserID:     0,
				CategoryID: 1,
				Amount:     "150.50",
				Date:       "2026-07-28",
				Type:       "expense",
			},
			wantErr: ErrInvalidTransactionInput,
		},
		{
			name: "rejects missing category id",
			input: CreateTransactionInput{
				UserID:     1,
				CategoryID: 0,
				Amount:     "150.50",
				Date:       "2026-07-28",
				Type:       "expense",
			},
			wantErr: ErrInvalidTransactionInput,
		},
		{
			name: "rejects invalid amount",
			input: CreateTransactionInput{
				UserID:     1,
				CategoryID: 1,
				Amount:     "abc",
				Date:       "2026-07-28",
				Type:       "expense",
			},
			wantErr: ErrInvalidTransactionInput,
		},
		{
			name: "rejects zero amount",
			input: CreateTransactionInput{
				UserID:     1,
				CategoryID: 1,
				Amount:     "0",
				Date:       "2026-07-28",
				Type:       "expense",
			},
			wantErr: ErrInvalidTransactionInput,
		},
		{
			name: "rejects invalid date format",
			input: CreateTransactionInput{
				UserID:     1,
				CategoryID: 1,
				Amount:     "150.50",
				Date:       "28-07-2026",
				Type:       "expense",
			},
			wantErr: ErrInvalidTransactionInput,
		},
		{
			name: "rejects invalid type",
			input: CreateTransactionInput{
				UserID:     1,
				CategoryID: 1,
				Amount:     "150.50",
				Date:       "2026-07-28",
				Type:       "transfer",
			},
			wantErr: ErrInvalidTransactionInput,
		},
		{
			name: "returns category not found when category does not belong to user",
			existingCategories: []models.Category{
				{
					BaseModel: models.BaseModel{ID: 1},
					UserID:    2,
					Name:      "Food",
					Type:      models.TransactionTypeExpense,
				},
			},
			input: CreateTransactionInput{
				UserID:     1,
				CategoryID: 1,
				Amount:     "150.50",
				Date:       "2026-07-28",
				Type:       "expense",
			},
			wantErr: ErrTransactionCategoryNotFound,
		},
		{
			name: "rejects category type mismatch",
			existingCategories: []models.Category{
				{
					BaseModel: models.BaseModel{ID: 1},
					UserID:    1,
					Name:      "Food",
					Type:      models.TransactionTypeExpense,
				},
			},
			input: CreateTransactionInput{
				UserID:     1,
				CategoryID: 1,
				Amount:     "150.50",
				Date:       "2026-07-28",
				Type:       "income",
			},
			wantErr: ErrTransactionCategoryTypeMismatch,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			transactionRepository := newFakeTransactionRepository()
			categoryRepository := newFakeCategoryRepository(tt.existingCategories...)
			dashboardCache := &fakeTransactionDashboardCache{}
			service := NewTransactionService(transactionRepository, categoryRepository, dashboardCache)

			transaction, err := service.Create(context.Background(), tt.input)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("expected error %v, got %v", tt.wantErr, err)
				}
				if len(dashboardCache.deletedUserIDs) != 0 {
					t.Fatalf("expected dashboard cache not to be invalidated, got %v", dashboardCache.deletedUserIDs)
				}

				return
			}

			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if transaction == nil {
				t.Fatal("expected transaction, got nil")
			}
			if transaction.ID == 0 {
				t.Error("expected transaction ID to be assigned")
			}
			assertTransactionMatches(t, transaction, tt.wantTransaction)
			if len(transactionRepository.transactions) != 1 {
				t.Fatalf("expected 1 transaction in repository, got %d", len(transactionRepository.transactions))
			}
			if tt.wantCacheDeleted {
				assertDashboardCacheDeletedForUser(t, dashboardCache, tt.input.UserID)
			}
		})
	}
}

func TestTransactionService_List(t *testing.T) {
	transactions := []models.Transaction{
		testTransaction(t, 1, 1, 1, "150.50", "2026-07-28", "expense"),
		testTransaction(t, 2, 1, 2, "10000.00", "2026-07-27", "income"),
		testTransaction(t, 3, 1, 1, "75.25", "2026-07-10", "expense"),
		testTransaction(t, 4, 2, 1, "999.99", "2026-07-28", "expense"),
	}

	tests := []struct {
		name         string
		input        ListTransactionsInput
		wantIDs      []uint64
		wantPage     int
		wantPageSize int
		wantTotal    int64
		wantPages    int
		wantErr      error
	}{
		{
			name: "lists transactions with default pagination",
			input: ListTransactionsInput{
				UserID: 1,
			},
			wantIDs:      []uint64{1, 2, 3},
			wantPage:     1,
			wantPageSize: 10,
			wantTotal:    3,
			wantPages:    1,
		},
		{
			name: "filters by normalized type",
			input: ListTransactionsInput{
				UserID: 1,
				Type:   " EXPENSE ",
			},
			wantIDs:      []uint64{1, 3},
			wantPage:     1,
			wantPageSize: 10,
			wantTotal:    2,
			wantPages:    1,
		},
		{
			name: "filters by category date range and amount range",
			input: ListTransactionsInput{
				UserID:     1,
				CategoryID: "1",
				StartDate:  "2026-07-01",
				EndDate:    "2026-07-20",
				MinAmount:  "50",
				MaxAmount:  "100",
			},
			wantIDs:      []uint64{3},
			wantPage:     1,
			wantPageSize: 10,
			wantTotal:    1,
			wantPages:    1,
		},
		{
			name: "applies pagination offset",
			input: ListTransactionsInput{
				UserID:   1,
				Page:     "2",
				PageSize: "1",
			},
			wantIDs:      []uint64{2},
			wantPage:     2,
			wantPageSize: 1,
			wantTotal:    3,
			wantPages:    3,
		},
		{
			name: "caps page size at maximum",
			input: ListTransactionsInput{
				UserID:   1,
				PageSize: "150",
			},
			wantIDs:      []uint64{1, 2, 3},
			wantPage:     1,
			wantPageSize: 100,
			wantTotal:    3,
			wantPages:    1,
		},
		{
			name: "rejects missing user id",
			input: ListTransactionsInput{
				UserID: 0,
			},
			wantErr: ErrInvalidTransactionInput,
		},
		{
			name: "rejects invalid type",
			input: ListTransactionsInput{
				UserID: 1,
				Type:   "transfer",
			},
			wantErr: ErrInvalidTransactionInput,
		},
		{
			name: "rejects invalid category id",
			input: ListTransactionsInput{
				UserID:     1,
				CategoryID: "abc",
			},
			wantErr: ErrInvalidTransactionInput,
		},
		{
			name: "rejects invalid date range",
			input: ListTransactionsInput{
				UserID:    1,
				StartDate: "2026-07-28",
				EndDate:   "2026-07-01",
			},
			wantErr: ErrInvalidTransactionInput,
		},
		{
			name: "rejects invalid amount range",
			input: ListTransactionsInput{
				UserID:    1,
				MinAmount: "200",
				MaxAmount: "100",
			},
			wantErr: ErrInvalidTransactionInput,
		},
		{
			name: "rejects invalid page",
			input: ListTransactionsInput{
				UserID: 1,
				Page:   "0",
			},
			wantErr: ErrInvalidTransactionInput,
		},
		{
			name: "rejects invalid page size",
			input: ListTransactionsInput{
				UserID:   1,
				PageSize: "0",
			},
			wantErr: ErrInvalidTransactionInput,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			transactionRepository := newFakeTransactionRepository(transactions...)
			categoryRepository := newFakeCategoryRepository()
			service := NewTransactionService(transactionRepository, categoryRepository)

			result, err := service.List(context.Background(), tt.input)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("expected error %v, got %v", tt.wantErr, err)
				}

				return
			}

			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			assertTransactionIDs(t, result.Transactions, tt.wantIDs)
			if result.Page != tt.wantPage {
				t.Errorf("expected page %d, got %d", tt.wantPage, result.Page)
			}
			if result.PageSize != tt.wantPageSize {
				t.Errorf("expected page size %d, got %d", tt.wantPageSize, result.PageSize)
			}
			if result.Total != tt.wantTotal {
				t.Errorf("expected total %d, got %d", tt.wantTotal, result.Total)
			}
			if result.TotalPages != tt.wantPages {
				t.Errorf("expected total pages %d, got %d", tt.wantPages, result.TotalPages)
			}
		})
	}
}

func TestTransactionService_Update(t *testing.T) {
	tests := []struct {
		name                 string
		existingTransactions []models.Transaction
		existingCategories   []models.Category
		input                UpdateTransactionInput
		wantTransaction      *models.Transaction
		wantErr              error
		wantCacheDeleted     bool
	}{
		{
			name: "updates transaction and invalidates dashboard cache",
			existingTransactions: []models.Transaction{
				testTransaction(t, 1, 1, 1, "150.50", "2026-07-28", "expense"),
			},
			existingCategories: []models.Category{
				{
					BaseModel: models.BaseModel{ID: 2},
					UserID:    1,
					Name:      "Groceries",
					Type:      models.TransactionTypeExpense,
				},
			},
			input: UpdateTransactionInput{
				UserID:        1,
				TransactionID: 1,
				CategoryID:    2,
				Amount:        "200.75",
				Description:   "  Haftalık market  ",
				Date:          "2026-07-29",
				Type:          " EXPENSE ",
			},
			wantTransaction: &models.Transaction{
				UserID:      1,
				CategoryID:  2,
				Amount:      decimal.RequireFromString("200.75"),
				Description: "Haftalık market",
				Date:        mustDate(t, "2026-07-29"),
				Type:        models.TransactionTypeExpense,
			},
			wantCacheDeleted: true,
		},
		{
			name: "rejects missing transaction id",
			input: UpdateTransactionInput{
				UserID:        1,
				TransactionID: 0,
				CategoryID:    1,
				Amount:        "150.50",
				Date:          "2026-07-28",
				Type:          "expense",
			},
			wantErr: ErrInvalidTransactionInput,
		},
		{
			name: "returns transaction not found when transaction does not belong to user",
			existingTransactions: []models.Transaction{
				testTransaction(t, 1, 2, 1, "150.50", "2026-07-28", "expense"),
			},
			existingCategories: []models.Category{
				{
					BaseModel: models.BaseModel{ID: 1},
					UserID:    1,
					Name:      "Food",
					Type:      models.TransactionTypeExpense,
				},
			},
			input: UpdateTransactionInput{
				UserID:        1,
				TransactionID: 1,
				CategoryID:    1,
				Amount:        "150.50",
				Date:          "2026-07-28",
				Type:          "expense",
			},
			wantErr: ErrTransactionNotFound,
		},
		{
			name: "returns category not found when category does not belong to user",
			existingTransactions: []models.Transaction{
				testTransaction(t, 1, 1, 1, "150.50", "2026-07-28", "expense"),
			},
			existingCategories: []models.Category{
				{
					BaseModel: models.BaseModel{ID: 2},
					UserID:    2,
					Name:      "Food",
					Type:      models.TransactionTypeExpense,
				},
			},
			input: UpdateTransactionInput{
				UserID:        1,
				TransactionID: 1,
				CategoryID:    2,
				Amount:        "150.50",
				Date:          "2026-07-28",
				Type:          "expense",
			},
			wantErr: ErrTransactionCategoryNotFound,
		},
		{
			name: "rejects category type mismatch",
			existingTransactions: []models.Transaction{
				testTransaction(t, 1, 1, 1, "150.50", "2026-07-28", "expense"),
			},
			existingCategories: []models.Category{
				{
					BaseModel: models.BaseModel{ID: 1},
					UserID:    1,
					Name:      "Food",
					Type:      models.TransactionTypeExpense,
				},
			},
			input: UpdateTransactionInput{
				UserID:        1,
				TransactionID: 1,
				CategoryID:    1,
				Amount:        "150.50",
				Date:          "2026-07-28",
				Type:          "income",
			},
			wantErr: ErrTransactionCategoryTypeMismatch,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			transactionRepository := newFakeTransactionRepository(tt.existingTransactions...)
			categoryRepository := newFakeCategoryRepository(tt.existingCategories...)
			dashboardCache := &fakeTransactionDashboardCache{}
			service := NewTransactionService(transactionRepository, categoryRepository, dashboardCache)

			transaction, err := service.Update(context.Background(), tt.input)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("expected error %v, got %v", tt.wantErr, err)
				}
				if len(dashboardCache.deletedUserIDs) != 0 {
					t.Fatalf("expected dashboard cache not to be invalidated, got %v", dashboardCache.deletedUserIDs)
				}

				return
			}

			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if transaction == nil {
				t.Fatal("expected transaction, got nil")
			}
			assertTransactionMatches(t, transaction, tt.wantTransaction)
			if tt.wantCacheDeleted {
				assertDashboardCacheDeletedForUser(t, dashboardCache, tt.input.UserID)
			}
		})
	}
}

func TestTransactionService_Delete(t *testing.T) {
	tests := []struct {
		name                 string
		existingTransactions []models.Transaction
		input                DeleteTransactionInput
		wantErr              error
		wantRemaining        int
		wantCacheDeleted     bool
	}{
		{
			name: "deletes transaction and invalidates dashboard cache",
			existingTransactions: []models.Transaction{
				testTransaction(t, 1, 1, 1, "150.50", "2026-07-28", "expense"),
				testTransaction(t, 2, 1, 2, "10000.00", "2026-07-27", "income"),
			},
			input: DeleteTransactionInput{
				UserID:        1,
				TransactionID: 1,
			},
			wantRemaining:    1,
			wantCacheDeleted: true,
		},
		{
			name: "rejects missing user id",
			input: DeleteTransactionInput{
				UserID:        0,
				TransactionID: 1,
			},
			wantErr: ErrInvalidTransactionInput,
		},
		{
			name: "rejects missing transaction id",
			input: DeleteTransactionInput{
				UserID:        1,
				TransactionID: 0,
			},
			wantErr: ErrInvalidTransactionInput,
		},
		{
			name: "returns transaction not found when transaction does not belong to user",
			existingTransactions: []models.Transaction{
				testTransaction(t, 1, 2, 1, "150.50", "2026-07-28", "expense"),
			},
			input: DeleteTransactionInput{
				UserID:        1,
				TransactionID: 1,
			},
			wantErr: ErrTransactionNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			transactionRepository := newFakeTransactionRepository(tt.existingTransactions...)
			categoryRepository := newFakeCategoryRepository()
			dashboardCache := &fakeTransactionDashboardCache{}
			service := NewTransactionService(transactionRepository, categoryRepository, dashboardCache)

			err := service.Delete(context.Background(), tt.input)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("expected error %v, got %v", tt.wantErr, err)
				}
				if len(dashboardCache.deletedUserIDs) != 0 {
					t.Fatalf("expected dashboard cache not to be invalidated, got %v", dashboardCache.deletedUserIDs)
				}

				return
			}

			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if len(transactionRepository.transactions) != tt.wantRemaining {
				t.Fatalf("expected %d remaining transactions, got %d", tt.wantRemaining, len(transactionRepository.transactions))
			}
			if tt.wantCacheDeleted {
				assertDashboardCacheDeletedForUser(t, dashboardCache, tt.input.UserID)
			}
		})
	}
}

func assertTransactionMatches(t *testing.T, got *models.Transaction, want *models.Transaction) {
	t.Helper()

	if got.UserID != want.UserID {
		t.Errorf("expected user ID %d, got %d", want.UserID, got.UserID)
	}
	if got.CategoryID != want.CategoryID {
		t.Errorf("expected category ID %d, got %d", want.CategoryID, got.CategoryID)
	}
	if !got.Amount.Equal(want.Amount) {
		t.Errorf("expected amount %s, got %s", want.Amount, got.Amount)
	}
	if got.Description != want.Description {
		t.Errorf("expected description %q, got %q", want.Description, got.Description)
	}
	if !got.Date.Equal(want.Date) {
		t.Errorf("expected date %s, got %s", want.Date.Format(time.DateOnly), got.Date.Format(time.DateOnly))
	}
	if got.Type != want.Type {
		t.Errorf("expected type %q, got %q", want.Type, got.Type)
	}
}

func assertTransactionIDs(t *testing.T, transactions []models.Transaction, wantIDs []uint64) {
	t.Helper()

	if len(transactions) != len(wantIDs) {
		t.Fatalf("expected transaction IDs %v, got %v", wantIDs, transactionIDs(transactions))
	}

	for index, transaction := range transactions {
		if transaction.ID != wantIDs[index] {
			t.Fatalf("expected transaction IDs %v, got %v", wantIDs, transactionIDs(transactions))
		}
	}
}

func transactionIDs(transactions []models.Transaction) []uint64 {
	ids := make([]uint64, 0, len(transactions))
	for _, transaction := range transactions {
		ids = append(ids, transaction.ID)
	}

	return ids
}

func testTransaction(t *testing.T, id, userID, categoryID uint64, amount string, date string, transactionType string) models.Transaction {
	t.Helper()

	return models.Transaction{
		BaseModel:  models.BaseModel{ID: id},
		UserID:     userID,
		CategoryID: categoryID,
		Amount:     decimal.RequireFromString(amount),
		Date:       mustDate(t, date),
		Type:       models.TransactionType(transactionType),
	}
}

func assertDashboardCacheDeletedForUser(t *testing.T, dashboardCache *fakeTransactionDashboardCache, userID uint64) {
	t.Helper()

	if len(dashboardCache.deletedUserIDs) != 1 {
		t.Fatalf("expected dashboard cache to be invalidated once, got %d times", len(dashboardCache.deletedUserIDs))
	}
	if dashboardCache.deletedUserIDs[0] != userID {
		t.Fatalf("expected dashboard cache to be invalidated for user %d, got user %d", userID, dashboardCache.deletedUserIDs[0])
	}
}

func mustDate(t *testing.T, value string) time.Time {
	t.Helper()

	date, err := time.Parse(time.DateOnly, value)
	if err != nil {
		t.Fatalf("parse date %q: %v", value, err)
	}

	return date
}
