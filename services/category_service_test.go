package services

import (
	"errors"
	"testing"
)

func TestNormalizeAndValidateCreateCategoryInput(t *testing.T) {
	tests := []struct {
		name    string
		input   CreateCategoryInput
		want    CreateCategoryInput
		wantErr error
	}{
		{
			name: "valid input is normalized",
			input: CreateCategoryInput{
				UserID: 12,
				Name:   "  Market ",
				Type:   " EXPENSE ",
			},
			want: CreateCategoryInput{
				UserID: 12,
				Name:   "Market",
				Type:   "expense",
			},
		},
		{
			name: "missing user id",
			input: CreateCategoryInput{
				Name: "Market",
				Type: "expense",
			},
			wantErr: ErrInvalidCategoryInput,
		},
		{
			name: "missing name",
			input: CreateCategoryInput{
				UserID: 12,
				Name:   "",
				Type:   "expense",
			},
			wantErr: ErrInvalidCategoryInput,
		},
		{
			name: "invalid type",
			input: CreateCategoryInput{
				UserID: 12,
				Name:   "Market",
				Type:   "saving",
			},
			wantErr: ErrInvalidCategoryInput,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := normalizeAndValidateCreateCategoryInput(tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if err != nil {
				return
			}
			if got != tt.want {
				t.Fatalf("input = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestCategoryServiceListRejectsMissingUserID(t *testing.T) {
	service := NewCategoryService(nil)

	_, err := service.List(t.Context(), 0)
	if !errors.Is(err, ErrInvalidCategoryInput) {
		t.Fatalf("error = %v, want %v", err, ErrInvalidCategoryInput)
	}
}

func TestNormalizeAndValidateUpdateCategoryInput(t *testing.T) {
	tests := []struct {
		name    string
		input   UpdateCategoryInput
		want    UpdateCategoryInput
		wantErr error
	}{
		{
			name: "valid input is normalized",
			input: UpdateCategoryInput{
				UserID:     12,
				CategoryID: 34,
				Name:       "  Salary ",
				Type:       " INCOME ",
			},
			want: UpdateCategoryInput{
				UserID:     12,
				CategoryID: 34,
				Name:       "Salary",
				Type:       "income",
			},
		},
		{
			name: "missing category id",
			input: UpdateCategoryInput{
				UserID: 12,
				Name:   "Salary",
				Type:   "income",
			},
			wantErr: ErrInvalidCategoryInput,
		},
		{
			name: "invalid type",
			input: UpdateCategoryInput{
				UserID:     12,
				CategoryID: 34,
				Name:       "Salary",
				Type:       "saving",
			},
			wantErr: ErrInvalidCategoryInput,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := normalizeAndValidateUpdateCategoryInput(tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if err != nil {
				return
			}
			if got != tt.want {
				t.Fatalf("input = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestCategoryServiceDeleteRejectsMissingIDs(t *testing.T) {
	tests := []struct {
		name       string
		userID     uint64
		categoryID uint64
	}{
		{
			name:       "missing user id",
			userID:     0,
			categoryID: 12,
		},
		{
			name:       "missing category id",
			userID:     12,
			categoryID: 0,
		},
	}

	service := NewCategoryService(nil)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.Delete(t.Context(), tt.userID, tt.categoryID)
			if !errors.Is(err, ErrInvalidCategoryInput) {
				t.Fatalf("error = %v, want %v", err, ErrInvalidCategoryInput)
			}
		})
	}
}
