package dto

import (
	"time"

	"github.com/muratakdere/expense-tracker/models"
)

type CreateCategoryRequest struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

type UpdateCategoryRequest struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

type CategoryResponse struct {
	ID        uint64                 `json:"id"`
	Name      string                 `json:"name"`
	Type      models.TransactionType `json:"type"`
	CreatedAt time.Time              `json:"created_at"`
}

type CategoryDataResponse struct {
	Data CategoryResponse `json:"data"`
}

type CategoryListDataResponse struct {
	Data []CategoryResponse `json:"data"`
}

func NewCategoryResponse(category models.Category) CategoryResponse {
	return CategoryResponse{
		ID:        category.ID,
		Name:      category.Name,
		Type:      category.Type,
		CreatedAt: category.CreatedAt,
	}
}

func NewCategoryResponses(categories []models.Category) []CategoryResponse {
	responses := make([]CategoryResponse, 0, len(categories))
	for _, category := range categories {
		responses = append(responses, NewCategoryResponse(category))
	}

	return responses
}
