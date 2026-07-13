package services

import (
	"errors"
	"testing"

	"github.com/muratakdere/expense-tracker/models"
	"github.com/shopspring/decimal"
)

func TestNormalizeAndValidateCreateTransactionInput(t *testing.T) {
	tests := []struct {
		name    string
		input   CreateTransactionInput
		want    normalizedCreateTransactionInput
		wantErr error
	}{
		{
			name: "valid input is normalized",
			input: CreateTransactionInput{
				UserID:      12,
				CategoryID:  34,
				Amount:      " 125.50 ",
				Description: "  Market alışverişi ",
				Date:        "2026-07-12",
				Type:        " EXPENSE ",
			},
			want: normalizedCreateTransactionInput{
				UserID:      12,
				CategoryID:  34,
				Amount:      decimal.RequireFromString("125.50"),
				Description: "Market alışverişi",
				Type:        models.TransactionTypeExpense,
			},
		},
		{
			name: "invalid amount",
			input: CreateTransactionInput{
				UserID:     12,
				CategoryID: 34,
				Amount:     "abc",
				Date:       "2026-07-12",
				Type:       "expense",
			},
			wantErr: ErrInvalidTransactionInput,
		},
		{
			name: "zero amount",
			input: CreateTransactionInput{
				UserID:     12,
				CategoryID: 34,
				Amount:     "0",
				Date:       "2026-07-12",
				Type:       "expense",
			},
			wantErr: ErrInvalidTransactionInput,
		},
		{
			name: "invalid date",
			input: CreateTransactionInput{
				UserID:     12,
				CategoryID: 34,
				Amount:     "125.50",
				Date:       "12-07-2026",
				Type:       "expense",
			},
			wantErr: ErrInvalidTransactionInput,
		},
		{
			name: "invalid type",
			input: CreateTransactionInput{
				UserID:     12,
				CategoryID: 34,
				Amount:     "125.50",
				Date:       "2026-07-12",
				Type:       "saving",
			},
			wantErr: ErrInvalidTransactionInput,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := normalizeAndValidateCreateTransactionInput(tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if err != nil {
				return
			}
			if got.UserID != tt.want.UserID ||
				got.CategoryID != tt.want.CategoryID ||
				!got.Amount.Equal(tt.want.Amount) ||
				got.Description != tt.want.Description ||
				got.Type != tt.want.Type {
				t.Fatalf("input = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestNormalizeAndValidateUpdateTransactionInput(t *testing.T) {
	tests := []struct {
		name    string
		input   UpdateTransactionInput
		want    normalizedUpdateTransactionInput
		wantErr error
	}{
		{
			name: "valid input is normalized",
			input: UpdateTransactionInput{
				UserID:        12,
				TransactionID: 56,
				CategoryID:    34,
				Amount:        " 99.90 ",
				Description:   "  Updated market ",
				Date:          "2026-07-13",
				Type:          " EXPENSE ",
			},
			want: normalizedUpdateTransactionInput{
				UserID:        12,
				TransactionID: 56,
				CategoryID:    34,
				Amount:        decimal.RequireFromString("99.90"),
				Description:   "Updated market",
				Type:          models.TransactionTypeExpense,
			},
		},
		{
			name: "missing transaction id",
			input: UpdateTransactionInput{
				UserID:     12,
				CategoryID: 34,
				Amount:     "99.90",
				Date:       "2026-07-13",
				Type:       "expense",
			},
			wantErr: ErrInvalidTransactionInput,
		},
		{
			name: "missing category id",
			input: UpdateTransactionInput{
				UserID:        12,
				TransactionID: 56,
				Amount:        "99.90",
				Date:          "2026-07-13",
				Type:          "expense",
			},
			wantErr: ErrInvalidTransactionInput,
		},
		{
			name: "invalid amount",
			input: UpdateTransactionInput{
				UserID:        12,
				TransactionID: 56,
				CategoryID:    34,
				Amount:        "abc",
				Date:          "2026-07-13",
				Type:          "expense",
			},
			wantErr: ErrInvalidTransactionInput,
		},
		{
			name: "invalid date",
			input: UpdateTransactionInput{
				UserID:        12,
				TransactionID: 56,
				CategoryID:    34,
				Amount:        "99.90",
				Date:          "13-07-2026",
				Type:          "expense",
			},
			wantErr: ErrInvalidTransactionInput,
		},
		{
			name: "invalid type",
			input: UpdateTransactionInput{
				UserID:        12,
				TransactionID: 56,
				CategoryID:    34,
				Amount:        "99.90",
				Date:          "2026-07-13",
				Type:          "saving",
			},
			wantErr: ErrInvalidTransactionInput,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := normalizeAndValidateUpdateTransactionInput(tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if err != nil {
				return
			}
			if got.UserID != tt.want.UserID ||
				got.TransactionID != tt.want.TransactionID ||
				got.CategoryID != tt.want.CategoryID ||
				!got.Amount.Equal(tt.want.Amount) ||
				got.Description != tt.want.Description ||
				got.Type != tt.want.Type {
				t.Fatalf("input = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestNormalizeAndValidateDeleteTransactionInput(t *testing.T) {
	tests := []struct {
		name    string
		input   DeleteTransactionInput
		want    normalizedDeleteTransactionInput
		wantErr error
	}{
		{
			name: "valid input",
			input: DeleteTransactionInput{
				UserID:        12,
				TransactionID: 56,
			},
			want: normalizedDeleteTransactionInput{
				UserID:        12,
				TransactionID: 56,
			},
		},
		{
			name: "missing user id",
			input: DeleteTransactionInput{
				TransactionID: 56,
			},
			wantErr: ErrInvalidTransactionInput,
		},
		{
			name: "missing transaction id",
			input: DeleteTransactionInput{
				UserID: 12,
			},
			wantErr: ErrInvalidTransactionInput,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := normalizeAndValidateDeleteTransactionInput(tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if err != nil {
				return
			}
			if got.UserID != tt.want.UserID ||
				got.TransactionID != tt.want.TransactionID {
				t.Fatalf("input = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestNormalizeAndValidateListTransactionsInput(t *testing.T) {
	tests := []struct {
		name    string
		input   ListTransactionsInput
		want    normalizedListTransactionsInput
		wantErr error
	}{
		{
			name: "defaults are applied",
			input: ListTransactionsInput{
				UserID: 12,
			},
			want: normalizedListTransactionsInput{
				UserID:   12,
				Page:     1,
				PageSize: 10,
				Offset:   0,
			},
		},
		{
			name: "valid filters are normalized",
			input: ListTransactionsInput{
				UserID:     12,
				Type:       " EXPENSE ",
				CategoryID: "34",
				StartDate:  "2026-07-01",
				EndDate:    "2026-07-31",
				MinAmount:  "50.25",
				MaxAmount:  "500.75",
				Page:       "3",
				PageSize:   "20",
			},
			want: normalizedListTransactionsInput{
				UserID:     12,
				CategoryID: 34,
				Page:       3,
				PageSize:   20,
				Offset:     40,
			},
		},
		{
			name: "page size is capped",
			input: ListTransactionsInput{
				UserID:   12,
				PageSize: "1000",
			},
			want: normalizedListTransactionsInput{
				UserID:   12,
				Page:     1,
				PageSize: 100,
				Offset:   0,
			},
		},
		{
			name: "invalid type",
			input: ListTransactionsInput{
				UserID: 12,
				Type:   "saving",
			},
			wantErr: ErrInvalidTransactionInput,
		},
		{
			name: "invalid category id",
			input: ListTransactionsInput{
				UserID:     12,
				CategoryID: "abc",
			},
			wantErr: ErrInvalidTransactionInput,
		},
		{
			name: "invalid start date",
			input: ListTransactionsInput{
				UserID:    12,
				StartDate: "01-07-2026",
			},
			wantErr: ErrInvalidTransactionInput,
		},
		{
			name: "end date before start date",
			input: ListTransactionsInput{
				UserID:    12,
				StartDate: "2026-07-31",
				EndDate:   "2026-07-01",
			},
			wantErr: ErrInvalidTransactionInput,
		},
		{
			name: "invalid min amount",
			input: ListTransactionsInput{
				UserID:    12,
				MinAmount: "abc",
			},
			wantErr: ErrInvalidTransactionInput,
		},
		{
			name: "min amount greater than max amount",
			input: ListTransactionsInput{
				UserID:    12,
				MinAmount: "500",
				MaxAmount: "50",
			},
			wantErr: ErrInvalidTransactionInput,
		},
		{
			name: "invalid page",
			input: ListTransactionsInput{
				UserID: 12,
				Page:   "0",
			},
			wantErr: ErrInvalidTransactionInput,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := normalizeAndValidateListTransactionsInput(tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if err != nil {
				return
			}
			if got.UserID != tt.want.UserID ||
				got.CategoryID != tt.want.CategoryID ||
				got.Page != tt.want.Page ||
				got.PageSize != tt.want.PageSize ||
				got.Offset != tt.want.Offset {
				t.Fatalf("input = %+v, want %+v", got, tt.want)
			}
			if tt.input.Type != "" && (got.Type == nil || *got.Type != models.TransactionTypeExpense) {
				t.Fatalf("type = %v, want %v", got.Type, models.TransactionTypeExpense)
			}
		})
	}
}

func TestCalculateTotalPages(t *testing.T) {
	tests := []struct {
		name     string
		total    int64
		pageSize int
		want     int
	}{
		{name: "zero total", total: 0, pageSize: 10, want: 0},
		{name: "exact pages", total: 20, pageSize: 10, want: 2},
		{name: "partial last page", total: 21, pageSize: 10, want: 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := calculateTotalPages(tt.total, tt.pageSize)
			if got != tt.want {
				t.Fatalf("total pages = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestTransactionServiceListRejectsMissingUserID(t *testing.T) {
	service := NewTransactionService(nil, nil)

	_, err := service.List(t.Context(), ListTransactionsInput{})
	if !errors.Is(err, ErrInvalidTransactionInput) {
		t.Fatalf("error = %v, want %v", err, ErrInvalidTransactionInput)
	}
}
