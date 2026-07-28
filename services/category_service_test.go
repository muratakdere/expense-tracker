package services

import (
	"context"
	"errors"
	"testing"

	"github.com/muratakdere/expense-tracker/models"
	"github.com/muratakdere/expense-tracker/repositories"
)

type fakeCategoryRepository struct {
	categories []models.Category
	nextID     uint64
}

func newFakeCategoryRepository(categories ...models.Category) *fakeCategoryRepository {
	repository := &fakeCategoryRepository{
		categories: make([]models.Category, 0, len(categories)),
		nextID:     1,
	}

	for _, category := range categories {
		if category.ID == 0 {
			category.ID = repository.nextID
			repository.nextID++
		}
		if category.ID >= repository.nextID {
			repository.nextID = category.ID + 1
		}

		repository.categories = append(repository.categories, category)
	}

	return repository
}

func (r *fakeCategoryRepository) Create(ctx context.Context, category *models.Category) error {
	category.ID = r.nextID
	r.nextID++

	r.categories = append(r.categories, *category)

	return nil
}

func (r *fakeCategoryRepository) Delete(ctx context.Context, category *models.Category) error {
	for index, existingCategory := range r.categories {
		if existingCategory.ID == category.ID {
			r.categories = append(r.categories[:index], r.categories[index+1:]...)
			return nil
		}
	}

	return repositories.ErrCategoryNotFound
}

func (r *fakeCategoryRepository) FindAllByUserID(ctx context.Context, userID uint64) ([]models.Category, error) {
	categories := make([]models.Category, 0)

	for _, category := range r.categories {
		if category.UserID == userID {
			categories = append(categories, category)
		}
	}

	return categories, nil
}

func (r *fakeCategoryRepository) FindByIDAndUserID(ctx context.Context, id, userID uint64) (*models.Category, error) {
	for index := range r.categories {
		category := &r.categories[index]
		if category.ID == id && category.UserID == userID {
			return category, nil
		}
	}

	return nil, repositories.ErrCategoryNotFound
}

func (r *fakeCategoryRepository) FindByUserIDNameAndType(ctx context.Context, userID uint64, name string, categoryType models.TransactionType) (*models.Category, error) {
	for index := range r.categories {
		category := &r.categories[index]
		if category.UserID == userID && category.Name == name && category.Type == categoryType {
			return category, nil
		}
	}

	return nil, repositories.ErrCategoryNotFound
}

func (r *fakeCategoryRepository) Update(ctx context.Context, category *models.Category) error {
	for index, existingCategory := range r.categories {
		if existingCategory.ID == category.ID {
			r.categories[index] = *category
			return nil
		}
	}

	return repositories.ErrCategoryNotFound
}

func TestCategoryService_Create(t *testing.T) {
	tests := []struct {
		name             string
		existingCategory []models.Category
		input            CreateCategoryInput
		wantCategory     *models.Category
		wantErr          error
	}{
		{
			name: "creates valid expense category",
			input: CreateCategoryInput{
				UserID: 1,
				Name:   "Food",
				Type:   "expense",
			},
			wantCategory: &models.Category{
				UserID: 1,
				Name:   "Food",
				Type:   models.TransactionTypeExpense,
			},
		},
		{
			name: "creates valid income category with normalized input",
			input: CreateCategoryInput{
				UserID: 1,
				Name:   "  Salary  ",
				Type:   " INCOME ",
			},
			wantCategory: &models.Category{
				UserID: 1,
				Name:   "Salary",
				Type:   models.TransactionTypeIncome,
			},
		},
		{
			name: "rejects missing user id",
			input: CreateCategoryInput{
				UserID: 0,
				Name:   "Food",
				Type:   "expense",
			},
			wantErr: ErrInvalidCategoryInput,
		},
		{
			name: "rejects empty name",
			input: CreateCategoryInput{
				UserID: 1,
				Name:   "   ",
				Type:   "expense",
			},
			wantErr: ErrInvalidCategoryInput,
		},
		{
			name: "rejects invalid type",
			input: CreateCategoryInput{
				UserID: 1,
				Name:   "Food",
				Type:   "invalid",
			},
			wantErr: ErrInvalidCategoryInput,
		},
		{
			name: "rejects duplicate category for same user name and type",
			existingCategory: []models.Category{
				{
					BaseModel: models.BaseModel{ID: 10},
					UserID:    1,
					Name:      "Food",
					Type:      models.TransactionTypeExpense,
				},
			},
			input: CreateCategoryInput{
				UserID: 1,
				Name:   "Food",
				Type:   "expense",
			},
			wantErr: ErrCategoryAlreadyExists,
		},
		{
			name: "allows same category name with different type",
			existingCategory: []models.Category{
				{
					BaseModel: models.BaseModel{ID: 10},
					UserID:    1,
					Name:      "Bonus",
					Type:      models.TransactionTypeIncome,
				},
			},
			input: CreateCategoryInput{
				UserID: 1,
				Name:   "Bonus",
				Type:   "expense",
			},
			wantCategory: &models.Category{
				UserID: 1,
				Name:   "Bonus",
				Type:   models.TransactionTypeExpense,
			},
		},
		{
			name: "allows same category name and type for different user",
			existingCategory: []models.Category{
				{
					BaseModel: models.BaseModel{ID: 10},
					UserID:    2,
					Name:      "Food",
					Type:      models.TransactionTypeExpense,
				},
			},
			input: CreateCategoryInput{
				UserID: 1,
				Name:   "Food",
				Type:   "expense",
			},
			wantCategory: &models.Category{
				UserID: 1,
				Name:   "Food",
				Type:   models.TransactionTypeExpense,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repository := newFakeCategoryRepository(tt.existingCategory...)
			service := NewCategoryService(repository)

			category, err := service.Create(context.Background(), tt.input)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("expected error %v, got %v", tt.wantErr, err)
				}

				return
			}

			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if category == nil {
				t.Fatal("expected category, got nil")
			}
			if category.ID == 0 {
				t.Error("expected category ID to be assigned")
			}
			if category.UserID != tt.wantCategory.UserID {
				t.Errorf("expected user ID %d, got %d", tt.wantCategory.UserID, category.UserID)
			}
			if category.Name != tt.wantCategory.Name {
				t.Errorf("expected name %q, got %q", tt.wantCategory.Name, category.Name)
			}
			if category.Type != tt.wantCategory.Type {
				t.Errorf("expected type %q, got %q", tt.wantCategory.Type, category.Type)
			}
		})
	}
}

func TestCategoryService_List(t *testing.T) {
	tests := []struct {
		name             string
		existingCategory []models.Category
		userID           uint64
		wantCount        int
		wantErr          error
	}{
		{
			name: "lists only categories that belong to user",
			existingCategory: []models.Category{
				{
					BaseModel: models.BaseModel{ID: 1},
					UserID:    1,
					Name:      "Food",
					Type:      models.TransactionTypeExpense,
				},
				{
					BaseModel: models.BaseModel{ID: 2},
					UserID:    1,
					Name:      "Salary",
					Type:      models.TransactionTypeIncome,
				},
				{
					BaseModel: models.BaseModel{ID: 3},
					UserID:    2,
					Name:      "Food",
					Type:      models.TransactionTypeExpense,
				},
			},
			userID:    1,
			wantCount: 2,
		},
		{
			name: "returns empty list when user has no categories",
			existingCategory: []models.Category{
				{
					BaseModel: models.BaseModel{ID: 1},
					UserID:    2,
					Name:      "Food",
					Type:      models.TransactionTypeExpense,
				},
			},
			userID:    1,
			wantCount: 0,
		},
		{
			name:    "rejects missing user id",
			userID:  0,
			wantErr: ErrInvalidCategoryInput,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repository := newFakeCategoryRepository(tt.existingCategory...)
			service := NewCategoryService(repository)

			categories, err := service.List(context.Background(), tt.userID)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("expected error %v, got %v", tt.wantErr, err)
				}

				return
			}

			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if len(categories) != tt.wantCount {
				t.Fatalf("expected %d categories, got %d", tt.wantCount, len(categories))
			}
			for _, category := range categories {
				if category.UserID != tt.userID {
					t.Errorf("expected category to belong to user %d, got user %d", tt.userID, category.UserID)
				}
			}
		})
	}
}

func TestCategoryService_Update(t *testing.T) {
	tests := []struct {
		name             string
		existingCategory []models.Category
		input            UpdateCategoryInput
		wantCategory     *models.Category
		wantErr          error
	}{
		{
			name: "updates category with normalized input",
			existingCategory: []models.Category{
				{
					BaseModel: models.BaseModel{ID: 1},
					UserID:    1,
					Name:      "Food",
					Type:      models.TransactionTypeExpense,
				},
			},
			input: UpdateCategoryInput{
				UserID:     1,
				CategoryID: 1,
				Name:       "  Groceries  ",
				Type:       " EXPENSE ",
			},
			wantCategory: &models.Category{
				UserID: 1,
				Name:   "Groceries",
				Type:   models.TransactionTypeExpense,
			},
		},
		{
			name: "rejects missing category id",
			input: UpdateCategoryInput{
				UserID:     1,
				CategoryID: 0,
				Name:       "Food",
				Type:       "expense",
			},
			wantErr: ErrInvalidCategoryInput,
		},
		{
			name: "returns not found when category does not belong to user",
			existingCategory: []models.Category{
				{
					BaseModel: models.BaseModel{ID: 1},
					UserID:    2,
					Name:      "Food",
					Type:      models.TransactionTypeExpense,
				},
			},
			input: UpdateCategoryInput{
				UserID:     1,
				CategoryID: 1,
				Name:       "Groceries",
				Type:       "expense",
			},
			wantErr: ErrCategoryNotFound,
		},
		{
			name: "rejects duplicate category for same user name and type",
			existingCategory: []models.Category{
				{
					BaseModel: models.BaseModel{ID: 1},
					UserID:    1,
					Name:      "Food",
					Type:      models.TransactionTypeExpense,
				},
				{
					BaseModel: models.BaseModel{ID: 2},
					UserID:    1,
					Name:      "Groceries",
					Type:      models.TransactionTypeExpense,
				},
			},
			input: UpdateCategoryInput{
				UserID:     1,
				CategoryID: 1,
				Name:       "Groceries",
				Type:       "expense",
			},
			wantErr: ErrCategoryAlreadyExists,
		},
		{
			name: "allows keeping same category name and type",
			existingCategory: []models.Category{
				{
					BaseModel: models.BaseModel{ID: 1},
					UserID:    1,
					Name:      "Food",
					Type:      models.TransactionTypeExpense,
				},
			},
			input: UpdateCategoryInput{
				UserID:     1,
				CategoryID: 1,
				Name:       "Food",
				Type:       "expense",
			},
			wantCategory: &models.Category{
				UserID: 1,
				Name:   "Food",
				Type:   models.TransactionTypeExpense,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repository := newFakeCategoryRepository(tt.existingCategory...)
			service := NewCategoryService(repository)

			category, err := service.Update(context.Background(), tt.input)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("expected error %v, got %v", tt.wantErr, err)
				}

				return
			}

			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if category == nil {
				t.Fatal("expected category, got nil")
			}
			if category.UserID != tt.wantCategory.UserID {
				t.Errorf("expected user ID %d, got %d", tt.wantCategory.UserID, category.UserID)
			}
			if category.Name != tt.wantCategory.Name {
				t.Errorf("expected name %q, got %q", tt.wantCategory.Name, category.Name)
			}
			if category.Type != tt.wantCategory.Type {
				t.Errorf("expected type %q, got %q", tt.wantCategory.Type, category.Type)
			}
		})
	}
}

func TestCategoryService_Delete(t *testing.T) {
	tests := []struct {
		name             string
		existingCategory []models.Category
		userID           uint64
		categoryID       uint64
		wantErr          error
		wantRemaining    int
	}{
		{
			name: "deletes category that belongs to user",
			existingCategory: []models.Category{
				{
					BaseModel: models.BaseModel{ID: 1},
					UserID:    1,
					Name:      "Food",
					Type:      models.TransactionTypeExpense,
				},
				{
					BaseModel: models.BaseModel{ID: 2},
					UserID:    1,
					Name:      "Salary",
					Type:      models.TransactionTypeIncome,
				},
			},
			userID:        1,
			categoryID:    1,
			wantRemaining: 1,
		},
		{
			name:       "rejects missing user id",
			userID:     0,
			categoryID: 1,
			wantErr:    ErrInvalidCategoryInput,
		},
		{
			name:       "rejects missing category id",
			userID:     1,
			categoryID: 0,
			wantErr:    ErrInvalidCategoryInput,
		},
		{
			name: "returns not found when category does not belong to user",
			existingCategory: []models.Category{
				{
					BaseModel: models.BaseModel{ID: 1},
					UserID:    2,
					Name:      "Food",
					Type:      models.TransactionTypeExpense,
				},
			},
			userID:     1,
			categoryID: 1,
			wantErr:    ErrCategoryNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repository := newFakeCategoryRepository(tt.existingCategory...)
			service := NewCategoryService(repository)

			err := service.Delete(context.Background(), tt.userID, tt.categoryID)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("expected error %v, got %v", tt.wantErr, err)
				}

				return
			}

			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if len(repository.categories) != tt.wantRemaining {
				t.Errorf("expected %d remaining categories, got %d", tt.wantRemaining, len(repository.categories))
			}
		})
	}
}
