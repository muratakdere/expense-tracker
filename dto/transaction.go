package dto

import (
	"time"

	"github.com/muratakdere/expense-tracker/models"
)

type CreateTransactionRequest struct {
	CategoryID  uint64 `json:"category_id"`
	Amount      string `json:"amount"`
	Description string `json:"description"`
	Date        string `json:"date"`
	Type        string `json:"type"`
}

type UpdateTransactionRequest struct {
	CategoryID  uint64 `json:"category_id"`
	Amount      string `json:"amount"`
	Description string `json:"description"`
	Date        string `json:"date"`
	Type        string `json:"type"`
}

type ListTransactionsRequest struct {
	Type       string `query:"type"`
	CategoryID string `query:"category_id"`
	StartDate  string `query:"start_date"`
	EndDate    string `query:"end_date"`
	MinAmount  string `query:"min_amount"`
	MaxAmount  string `query:"max_amount"`
	Page       string `query:"page"`
	PageSize   string `query:"page_size"`
}

type TransactionResponse struct {
	ID          uint64                 `json:"id"`
	CategoryID  uint64                 `json:"category_id"`
	Amount      string                 `json:"amount"`
	Description string                 `json:"description"`
	Date        string                 `json:"date"`
	Type        models.TransactionType `json:"type"`
	CreatedAt   time.Time              `json:"created_at"`
}

type PaginationMeta struct {
	Page       int   `json:"page"`
	PageSize   int   `json:"page_size"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

type TransactionDataResponse struct {
	Data TransactionResponse `json:"data"`
}

type TransactionListDataResponse struct {
	Data []TransactionResponse `json:"data"`
	Meta PaginationMeta        `json:"meta"`
}

func NewTransactionResponse(transaction models.Transaction) TransactionResponse {
	return TransactionResponse{
		ID:          transaction.ID,
		CategoryID:  transaction.CategoryID,
		Amount:      transaction.Amount.StringFixed(2),
		Description: transaction.Description,
		Date:        transaction.Date.Format(time.DateOnly),
		Type:        transaction.Type,
		CreatedAt:   transaction.CreatedAt,
	}
}

func NewTransactionResponses(transactions []models.Transaction) []TransactionResponse {
	responses := make([]TransactionResponse, 0, len(transactions))
	for _, transaction := range transactions {
		responses = append(responses, NewTransactionResponse(transaction))
	}

	return responses
}
