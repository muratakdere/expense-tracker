package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/muratakdere/expense-tracker/models"
	"github.com/muratakdere/expense-tracker/repositories"

	"github.com/shopspring/decimal"
)

var (
	ErrInvalidTransactionInput         = errors.New("invalid transaction input")
	ErrTransactionCategoryNotFound     = errors.New("transaction category not found")
	ErrTransactionCategoryTypeMismatch = errors.New("transaction category type mismatch")
	ErrTransactionNotFound             = errors.New("transaction not found")
)

type CreateTransactionInput struct {
	UserID      uint64
	CategoryID  uint64
	Amount      string
	Description string
	Date        string
	Type        string
}

type UpdateTransactionInput struct {
	UserID        uint64
	TransactionID uint64
	CategoryID    uint64
	Amount        string
	Description   string
	Date          string
	Type          string
}

type DeleteTransactionInput struct {
	UserID        uint64
	TransactionID uint64
}

type normalizedCreateTransactionInput struct {
	UserID      uint64
	CategoryID  uint64
	Amount      decimal.Decimal
	Description string
	Date        time.Time
	Type        models.TransactionType
}

type normalizedUpdateTransactionInput struct {
	UserID        uint64
	TransactionID uint64
	CategoryID    uint64
	Amount        decimal.Decimal
	Description   string
	Date          time.Time
	Type          models.TransactionType
}

type normalizedDeleteTransactionInput struct {
	UserID        uint64
	TransactionID uint64
}

type TransactionService struct {
	transactions repositories.TransactionRepository
	categories   repositories.CategoryRepository
}

func NewTransactionService(transactions repositories.TransactionRepository, categories repositories.CategoryRepository) *TransactionService {
	return &TransactionService{
		transactions: transactions,
		categories:   categories,
	}
}

func (s *TransactionService) Create(ctx context.Context, input CreateTransactionInput) (*models.Transaction, error) {
	normalizedInput, err := normalizeAndValidateCreateTransactionInput(input)
	if err != nil {
		return nil, err
	}

	category, err := s.categories.FindByIDAndUserID(ctx, normalizedInput.CategoryID, normalizedInput.UserID)
	if errors.Is(err, repositories.ErrCategoryNotFound) {
		return nil, ErrTransactionCategoryNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find category by id and user id: %w", err)
	}
	if category.Type != normalizedInput.Type {
		return nil, ErrTransactionCategoryTypeMismatch
	}

	transaction := &models.Transaction{
		UserID:      normalizedInput.UserID,
		CategoryID:  normalizedInput.CategoryID,
		Amount:      normalizedInput.Amount,
		Description: normalizedInput.Description,
		Date:        normalizedInput.Date,
		Type:        normalizedInput.Type,
	}

	if err := s.transactions.Create(ctx, transaction); err != nil {
		return nil, fmt.Errorf("create transaction: %w", err)
	}

	return transaction, nil
}

func (s *TransactionService) List(ctx context.Context, userID uint64) ([]models.Transaction, error) {
	if userID == 0 {
		return nil, fmt.Errorf("%w: user id is required", ErrInvalidTransactionInput)
	}

	transactions, err := s.transactions.FindAllByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("find transactions by user id: %w", err)
	}

	return transactions, nil
}

func (s *TransactionService) Update(ctx context.Context, input UpdateTransactionInput) (*models.Transaction, error) {
	normalizedInput, err := normalizeAndValidateUpdateTransactionInput(input)
	if err != nil {
		return nil, err
	}

	transaction, err := s.transactions.FindByIDAndUserID(ctx, normalizedInput.TransactionID, normalizedInput.UserID)
	if errors.Is(err, repositories.ErrTransactionNotFound) {
		return nil, ErrTransactionNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find transaction by id and user id: %w", err)
	}

	category, err := s.categories.FindByIDAndUserID(ctx, normalizedInput.CategoryID, normalizedInput.UserID)
	if errors.Is(err, repositories.ErrCategoryNotFound) {
		return nil, ErrTransactionCategoryNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find category by id and user id: %w", err)
	}
	if category.Type != normalizedInput.Type {
		return nil, ErrTransactionCategoryTypeMismatch
	}

	transaction.CategoryID = normalizedInput.CategoryID
	transaction.Amount = normalizedInput.Amount
	transaction.Description = normalizedInput.Description
	transaction.Date = normalizedInput.Date
	transaction.Type = normalizedInput.Type

	if err := s.transactions.Update(ctx, transaction); err != nil {
		return nil, fmt.Errorf("update transaction: %w", err)
	}

	return transaction, nil
}

func (s *TransactionService) Delete(ctx context.Context, input DeleteTransactionInput) error {
	normalizedInput, err := normalizeAndValidateDeleteTransactionInput(input)
	if err != nil {
		return err
	}

	transaction, err := s.transactions.FindByIDAndUserID(ctx, normalizedInput.TransactionID, normalizedInput.UserID)
	if errors.Is(err, repositories.ErrTransactionNotFound) {
		return ErrTransactionNotFound
	}
	if err != nil {
		return fmt.Errorf("find transaction by id and user id: %w", err)
	}

	if err := s.transactions.Delete(ctx, transaction); err != nil {
		return fmt.Errorf("delete transaction: %w", err)
	}

	return nil
}

func normalizeAndValidateCreateTransactionInput(input CreateTransactionInput) (normalizedCreateTransactionInput, error) {
	input.Amount = strings.TrimSpace(input.Amount)
	input.Description = strings.TrimSpace(input.Description)
	input.Date = strings.TrimSpace(input.Date)
	input.Type = strings.ToLower(strings.TrimSpace(input.Type))

	if input.UserID == 0 {
		return normalizedCreateTransactionInput{}, fmt.Errorf("%w: user id is required", ErrInvalidTransactionInput)
	}
	if input.CategoryID == 0 {
		return normalizedCreateTransactionInput{}, fmt.Errorf("%w: category id is required", ErrInvalidTransactionInput)
	}

	amount, err := decimal.NewFromString(input.Amount)
	if err != nil {
		return normalizedCreateTransactionInput{}, fmt.Errorf("%w: amount is invalid", ErrInvalidTransactionInput)
	}
	if !amount.IsPositive() {
		return normalizedCreateTransactionInput{}, fmt.Errorf("%w: amount must be greater than zero", ErrInvalidTransactionInput)
	}

	if len(input.Description) > 255 {
		return normalizedCreateTransactionInput{}, fmt.Errorf("%w: description must be at most 255 characters", ErrInvalidTransactionInput)
	}

	transactionDate, err := time.Parse(time.DateOnly, input.Date)
	if err != nil {
		return normalizedCreateTransactionInput{}, fmt.Errorf("%w: date must use YYYY-MM-DD format", ErrInvalidTransactionInput)
	}

	transactionType := models.TransactionType(input.Type)
	if !transactionType.IsValid() {
		return normalizedCreateTransactionInput{}, fmt.Errorf("%w: type must be income or expense", ErrInvalidTransactionInput)
	}

	return normalizedCreateTransactionInput{
		UserID:      input.UserID,
		CategoryID:  input.CategoryID,
		Amount:      amount,
		Description: input.Description,
		Date:        transactionDate,
		Type:        transactionType,
	}, nil
}

func normalizeAndValidateUpdateTransactionInput(input UpdateTransactionInput) (normalizedUpdateTransactionInput, error) {
	input.Amount = strings.TrimSpace(input.Amount)
	input.Description = strings.TrimSpace(input.Description)
	input.Date = strings.TrimSpace(input.Date)
	input.Type = strings.ToLower(strings.TrimSpace(input.Type))

	if input.UserID == 0 {
		return normalizedUpdateTransactionInput{}, fmt.Errorf("%w: user id is required", ErrInvalidTransactionInput)
	}
	if input.TransactionID == 0 {
		return normalizedUpdateTransactionInput{}, fmt.Errorf("%w: transaction id is required", ErrInvalidTransactionInput)
	}
	if input.CategoryID == 0 {
		return normalizedUpdateTransactionInput{}, fmt.Errorf("%w: category id is required", ErrInvalidTransactionInput)
	}

	amount, err := decimal.NewFromString(input.Amount)
	if err != nil {
		return normalizedUpdateTransactionInput{}, fmt.Errorf("%w: amount is invalid", ErrInvalidTransactionInput)
	}
	if !amount.IsPositive() {
		return normalizedUpdateTransactionInput{}, fmt.Errorf("%w: amount must be greater than zero", ErrInvalidTransactionInput)
	}

	if len(input.Description) > 255 {
		return normalizedUpdateTransactionInput{}, fmt.Errorf("%w: description must be at most 255 characters", ErrInvalidTransactionInput)
	}

	transactionDate, err := time.Parse(time.DateOnly, input.Date)
	if err != nil {
		return normalizedUpdateTransactionInput{}, fmt.Errorf("%w: date must use YYYY-MM-DD format", ErrInvalidTransactionInput)
	}

	transactionType := models.TransactionType(input.Type)
	if !transactionType.IsValid() {
		return normalizedUpdateTransactionInput{}, fmt.Errorf("%w: type must be income or expense", ErrInvalidTransactionInput)
	}

	return normalizedUpdateTransactionInput{
		UserID:        input.UserID,
		TransactionID: input.TransactionID,
		CategoryID:    input.CategoryID,
		Amount:        amount,
		Description:   input.Description,
		Date:          transactionDate,
		Type:          transactionType,
	}, nil
}

func normalizeAndValidateDeleteTransactionInput(input DeleteTransactionInput) (normalizedDeleteTransactionInput, error) {
	if input.UserID == 0 {
		return normalizedDeleteTransactionInput{}, fmt.Errorf("%w: user id is required", ErrInvalidTransactionInput)
	}
	if input.TransactionID == 0 {
		return normalizedDeleteTransactionInput{}, fmt.Errorf("%w: transaction id is required", ErrInvalidTransactionInput)
	}

	return normalizedDeleteTransactionInput{
		UserID:        input.UserID,
		TransactionID: input.TransactionID,
	}, nil
}
