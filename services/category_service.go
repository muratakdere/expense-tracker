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
)

type CreateCategoryInput struct {
	UserID uint64
	Name   string
	Type   string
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
