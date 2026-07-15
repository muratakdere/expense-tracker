package services

import (
	"context"
	"errors"
	"fmt"
	"strconv"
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

const (
	defaultTransactionListPage     = 1
	defaultTransactionListPageSize = 10
	maxTransactionListPageSize     = 100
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

type ListTransactionsInput struct {
	UserID     uint64
	Type       string
	CategoryID string
	StartDate  string
	EndDate    string
	MinAmount  string
	MaxAmount  string
	Page       string
	PageSize   string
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

type normalizedListTransactionsInput struct {
	UserID     uint64
	Type       *models.TransactionType
	CategoryID uint64
	StartDate  *time.Time
	EndDate    *time.Time
	MinAmount  *decimal.Decimal
	MaxAmount  *decimal.Decimal
	Page       int
	PageSize   int
	Offset     int
}

type TransactionListResult struct {
	Transactions []models.Transaction
	Page         int
	PageSize     int
	Total        int64
	TotalPages   int
}

type TransactionService struct {
	transactions   repositories.TransactionRepository
	categories     repositories.CategoryRepository
	dashboardCache DashboardCache
}

func NewTransactionService(transactions repositories.TransactionRepository, categories repositories.CategoryRepository, dashboardCache ...DashboardCache) *TransactionService {
	var cache DashboardCache
	if len(dashboardCache) > 0 {
		cache = dashboardCache[0]
	}

	return &TransactionService{
		transactions:   transactions,
		categories:     categories,
		dashboardCache: cache,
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

	s.invalidateDashboardCache(ctx, normalizedInput.UserID)

	return transaction, nil
}

func (s *TransactionService) List(ctx context.Context, input ListTransactionsInput) (TransactionListResult, error) {
	normalizedInput, err := normalizeAndValidateListTransactionsInput(input)
	if err != nil {
		return TransactionListResult{}, err
	}

	transactions, total, err := s.transactions.List(ctx, repositories.TransactionListFilter{
		UserID:     normalizedInput.UserID,
		Type:       normalizedInput.Type,
		CategoryID: normalizedInput.CategoryID,
		StartDate:  normalizedInput.StartDate,
		EndDate:    normalizedInput.EndDate,
		MinAmount:  normalizedInput.MinAmount,
		MaxAmount:  normalizedInput.MaxAmount,
		Limit:      normalizedInput.PageSize,
		Offset:     normalizedInput.Offset,
	})
	if err != nil {
		return TransactionListResult{}, fmt.Errorf("list transactions: %w", err)
	}

	return TransactionListResult{
		Transactions: transactions,
		Page:         normalizedInput.Page,
		PageSize:     normalizedInput.PageSize,
		Total:        total,
		TotalPages:   calculateTotalPages(total, normalizedInput.PageSize),
	}, nil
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

	s.invalidateDashboardCache(ctx, normalizedInput.UserID)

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

	s.invalidateDashboardCache(ctx, normalizedInput.UserID)

	return nil
}

func (s *TransactionService) invalidateDashboardCache(ctx context.Context, userID uint64) {
	if s.dashboardCache == nil {
		return
	}

	_ = s.dashboardCache.Delete(ctx, userID)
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

func normalizeAndValidateListTransactionsInput(input ListTransactionsInput) (normalizedListTransactionsInput, error) {
	input.Type = strings.ToLower(strings.TrimSpace(input.Type))
	input.CategoryID = strings.TrimSpace(input.CategoryID)
	input.StartDate = strings.TrimSpace(input.StartDate)
	input.EndDate = strings.TrimSpace(input.EndDate)
	input.MinAmount = strings.TrimSpace(input.MinAmount)
	input.MaxAmount = strings.TrimSpace(input.MaxAmount)
	input.Page = strings.TrimSpace(input.Page)
	input.PageSize = strings.TrimSpace(input.PageSize)

	if input.UserID == 0 {
		return normalizedListTransactionsInput{}, fmt.Errorf("%w: user id is required", ErrInvalidTransactionInput)
	}

	transactionType, err := parseOptionalTransactionType(input.Type)
	if err != nil {
		return normalizedListTransactionsInput{}, err
	}

	categoryID, err := parseOptionalUint64(input.CategoryID, "category id")
	if err != nil {
		return normalizedListTransactionsInput{}, err
	}

	startDate, err := parseOptionalDate(input.StartDate, "start date")
	if err != nil {
		return normalizedListTransactionsInput{}, err
	}

	endDate, err := parseOptionalDate(input.EndDate, "end date")
	if err != nil {
		return normalizedListTransactionsInput{}, err
	}

	if startDate != nil && endDate != nil && endDate.Before(*startDate) {
		return normalizedListTransactionsInput{}, fmt.Errorf("%w: end date must be after or equal to start date", ErrInvalidTransactionInput)
	}

	minAmount, err := parseOptionalAmount(input.MinAmount, "min amount")
	if err != nil {
		return normalizedListTransactionsInput{}, err
	}

	maxAmount, err := parseOptionalAmount(input.MaxAmount, "max amount")
	if err != nil {
		return normalizedListTransactionsInput{}, err
	}

	if minAmount != nil && maxAmount != nil && minAmount.GreaterThan(*maxAmount) {
		return normalizedListTransactionsInput{}, fmt.Errorf("%w: min amount must be less than or equal to max amount", ErrInvalidTransactionInput)
	}

	page, err := parsePage(input.Page)
	if err != nil {
		return normalizedListTransactionsInput{}, err
	}

	pageSize, err := parsePageSize(input.PageSize)
	if err != nil {
		return normalizedListTransactionsInput{}, err
	}

	return normalizedListTransactionsInput{
		UserID:     input.UserID,
		Type:       transactionType,
		CategoryID: categoryID,
		StartDate:  startDate,
		EndDate:    endDate,
		MinAmount:  minAmount,
		MaxAmount:  maxAmount,
		Page:       page,
		PageSize:   pageSize,
		Offset:     (page - 1) * pageSize,
	}, nil
}

func parseOptionalTransactionType(value string) (*models.TransactionType, error) {
	if value == "" {
		return nil, nil
	}

	transactionType := models.TransactionType(value)
	if !transactionType.IsValid() {
		return nil, fmt.Errorf("%w: type must be income or expense", ErrInvalidTransactionInput)
	}

	return &transactionType, nil
}

func parseOptionalUint64(value string, fieldName string) (uint64, error) {
	if value == "" {
		return 0, nil
	}

	parsed, err := strconv.ParseUint(value, 10, 64)
	if err != nil || parsed == 0 {
		return 0, fmt.Errorf("%w: %s is invalid", ErrInvalidTransactionInput, fieldName)
	}

	return parsed, nil
}

func parseOptionalDate(value string, fieldName string) (*time.Time, error) {
	if value == "" {
		return nil, nil
	}

	parsed, err := time.Parse(time.DateOnly, value)
	if err != nil {
		return nil, fmt.Errorf("%w: %s must use YYYY-MM-DD format", ErrInvalidTransactionInput, fieldName)
	}

	return &parsed, nil
}

func parseOptionalAmount(value string, fieldName string) (*decimal.Decimal, error) {
	if value == "" {
		return nil, nil
	}

	parsed, err := decimal.NewFromString(value)
	if err != nil {
		return nil, fmt.Errorf("%w: %s is invalid", ErrInvalidTransactionInput, fieldName)
	}
	if parsed.IsNegative() {
		return nil, fmt.Errorf("%w: %s must be greater than or equal to zero", ErrInvalidTransactionInput, fieldName)
	}

	return &parsed, nil
}

func parsePage(value string) (int, error) {
	if value == "" {
		return defaultTransactionListPage, nil
	}

	page, err := strconv.Atoi(value)
	if err != nil || page < 1 {
		return 0, fmt.Errorf("%w: page must be greater than or equal to 1", ErrInvalidTransactionInput)
	}

	return page, nil
}

func parsePageSize(value string) (int, error) {
	if value == "" {
		return defaultTransactionListPageSize, nil
	}

	pageSize, err := strconv.Atoi(value)
	if err != nil || pageSize < 1 {
		return 0, fmt.Errorf("%w: page size must be greater than or equal to 1", ErrInvalidTransactionInput)
	}
	if pageSize > maxTransactionListPageSize {
		return maxTransactionListPageSize, nil
	}

	return pageSize, nil
}

func calculateTotalPages(total int64, pageSize int) int {
	if total == 0 {
		return 0
	}

	return int((total + int64(pageSize) - 1) / int64(pageSize))
}
