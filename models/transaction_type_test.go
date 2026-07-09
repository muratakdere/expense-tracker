package models

import "testing"

func TestTransactionTypeIsValid(t *testing.T) {
	tests := []struct {
		name            string
		transactionType TransactionType
		want            bool
	}{
		{
			name:            "income is valid",
			transactionType: TransactionTypeIncome,
			want:            true,
		},
		{
			name:            "expense is valid",
			transactionType: TransactionTypeExpense,
			want:            true,
		},
		{
			name:            "empty value is invalid",
			transactionType: "",
			want:            false,
		},
		{
			name:            "unknown value is invalid",
			transactionType: "transfer",
			want:            false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.transactionType.IsValid(); got != tt.want {
				t.Fatalf("IsValid() = %v, want %v", got, tt.want)
			}
		})
	}
}
