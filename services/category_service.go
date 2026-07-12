package services

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/muratakdere/expense-tracker/models"
	"github.com/muratakdere/expense-tracker/repositories"
)

var (
	ErrInvalidCategoryInput  = errors.New("invalid category input")
	ErrCategoryAlreadyExists = errors.New("category already exists")
	ErrCategoryNotFound      = errors.New("category not found")
)

type CreateCategoryInput struct {
	UserID uint64
	Name   string
	Type   string
}

type UpdateCategoryInput struct {
	UserID     uint64
	CategoryID uint64
	Name       string
	Type       string
}

type CategoryService struct {
	categories repositories.CategoryRepository
}

func NewCategoryService(categories repositories.CategoryRepository) *CategoryService {
	return &CategoryService{categories: categories}
}

func (s *CategoryService) Create(ctx context.Context, input CreateCategoryInput) (*models.Category, error) {
	normalizedInput, err := normalizeAndValidateCreateCategoryInput(input)
	if err != nil {
		return nil, err
	}

	existingCategory, err := s.categories.FindByUserIDNameAndType(
		ctx,
		normalizedInput.UserID,
		normalizedInput.Name,
		models.TransactionType(normalizedInput.Type),
	)
	if err != nil && !errors.Is(err, repositories.ErrCategoryNotFound) {
		return nil, fmt.Errorf("find category by user name and type: %w", err)
	}
	if existingCategory != nil {
		return nil, ErrCategoryAlreadyExists
	}

	category := &models.Category{
		UserID: normalizedInput.UserID,
		Name:   normalizedInput.Name,
		Type:   models.TransactionType(normalizedInput.Type),
	}

	if err := s.categories.Create(ctx, category); err != nil {
		return nil, fmt.Errorf("create category: %w", err)
	}

	return category, nil
}

func (s *CategoryService) List(ctx context.Context, userID uint64) ([]models.Category, error) {
	if userID == 0 {
		return nil, fmt.Errorf("%w: user id is required", ErrInvalidCategoryInput)
	}

	categories, err := s.categories.FindAllByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("find categories by user id: %w", err)
	}

	return categories, nil
}

func (s *CategoryService) Update(ctx context.Context, input UpdateCategoryInput) (*models.Category, error) {
	normalizedInput, err := normalizeAndValidateUpdateCategoryInput(input)
	if err != nil {
		return nil, err
	}

	category, err := s.categories.FindByIDAndUserID(ctx, normalizedInput.CategoryID, normalizedInput.UserID)
	if errors.Is(err, repositories.ErrCategoryNotFound) {
		return nil, ErrCategoryNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find category by id and user id: %w", err)
	}

	existingCategory, err := s.categories.FindByUserIDNameAndType(
		ctx,
		normalizedInput.UserID,
		normalizedInput.Name,
		models.TransactionType(normalizedInput.Type),
	)
	if err != nil && !errors.Is(err, repositories.ErrCategoryNotFound) {
		return nil, fmt.Errorf("find category by user name and type: %w", err)
	}
	if existingCategory != nil && existingCategory.ID != category.ID {
		return nil, ErrCategoryAlreadyExists
	}

	category.Name = normalizedInput.Name
	category.Type = models.TransactionType(normalizedInput.Type)

	if err := s.categories.Update(ctx, category); err != nil {
		return nil, fmt.Errorf("update category: %w", err)
	}

	return category, nil
}

func (s *CategoryService) Delete(ctx context.Context, userID, categoryID uint64) error {
	if userID == 0 {
		return fmt.Errorf("%w: user id is required", ErrInvalidCategoryInput)
	}
	if categoryID == 0 {
		return fmt.Errorf("%w: category id is required", ErrInvalidCategoryInput)
	}

	category, err := s.categories.FindByIDAndUserID(ctx, categoryID, userID)
	if errors.Is(err, repositories.ErrCategoryNotFound) {
		return ErrCategoryNotFound
	}
	if err != nil {
		return fmt.Errorf("find category by id and user id: %w", err)
	}

	if err := s.categories.Delete(ctx, category); err != nil {
		return fmt.Errorf("delete category: %w", err)
	}

	return nil
}

func normalizeAndValidateCreateCategoryInput(input CreateCategoryInput) (CreateCategoryInput, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.Type = strings.ToLower(strings.TrimSpace(input.Type))

	if input.UserID == 0 {
		return CreateCategoryInput{}, fmt.Errorf("%w: user id is required", ErrInvalidCategoryInput)
	}
	if input.Name == "" {
		return CreateCategoryInput{}, fmt.Errorf("%w: name is required", ErrInvalidCategoryInput)
	}
	if len(input.Name) > 80 {
		return CreateCategoryInput{}, fmt.Errorf("%w: name must be at most 80 characters", ErrInvalidCategoryInput)
	}
	if !models.TransactionType(input.Type).IsValid() {
		return CreateCategoryInput{}, fmt.Errorf("%w: type must be income or expense", ErrInvalidCategoryInput)
	}

	return input, nil
}

func normalizeAndValidateUpdateCategoryInput(input UpdateCategoryInput) (UpdateCategoryInput, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.Type = strings.ToLower(strings.TrimSpace(input.Type))

	if input.UserID == 0 {
		return UpdateCategoryInput{}, fmt.Errorf("%w: user id is required", ErrInvalidCategoryInput)
	}
	if input.CategoryID == 0 {
		return UpdateCategoryInput{}, fmt.Errorf("%w: category id is required", ErrInvalidCategoryInput)
	}
	if input.Name == "" {
		return UpdateCategoryInput{}, fmt.Errorf("%w: name is required", ErrInvalidCategoryInput)
	}
	if len(input.Name) > 80 {
		return UpdateCategoryInput{}, fmt.Errorf("%w: name must be at most 80 characters", ErrInvalidCategoryInput)
	}
	if !models.TransactionType(input.Type).IsValid() {
		return UpdateCategoryInput{}, fmt.Errorf("%w: type must be income or expense", ErrInvalidCategoryInput)
	}

	return input, nil
}
