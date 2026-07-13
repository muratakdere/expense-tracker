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

type TransactionResponse struct {
	ID          uint64                 `json:"id"`
	CategoryID  uint64                 `json:"category_id"`
	Amount      string                 `json:"amount"`
	Description string                 `json:"description"`
	Date        string                 `json:"date"`
	Type        models.TransactionType `json:"type"`
	CreatedAt   time.Time              `json:"created_at"`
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
