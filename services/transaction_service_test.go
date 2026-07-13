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

func TestTransactionServiceListRejectsMissingUserID(t *testing.T) {
	service := NewTransactionService(nil, nil)

	_, err := service.List(t.Context(), 0)
	if !errors.Is(err, ErrInvalidTransactionInput) {
		t.Fatalf("error = %v, want %v", err, ErrInvalidTransactionInput)
	}
}
