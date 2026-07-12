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

func TestTransactionServiceListRejectsMissingUserID(t *testing.T) {
	service := NewTransactionService(nil, nil)

	_, err := service.List(t.Context(), 0)
	if !errors.Is(err, ErrInvalidTransactionInput) {
		t.Fatalf("error = %v, want %v", err, ErrInvalidTransactionInput)
	}
}
