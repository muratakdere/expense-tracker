package handlers

import (
	"errors"
	"strconv"

	"github.com/muratakdere/expense-tracker/dto"
	"github.com/muratakdere/expense-tracker/middleware"
	"github.com/muratakdere/expense-tracker/services"

	"github.com/gofiber/fiber/v3"
)

type TransactionHandler struct {
	transactionService *services.TransactionService
}

func NewTransactionHandler(transactionService *services.TransactionService) *TransactionHandler {
	return &TransactionHandler{transactionService: transactionService}
}

// Create godoc
// @Summary Create a transaction
// @Description Creates an income or expense transaction for the authenticated user.
// @Tags Transactions
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.CreateTransactionRequest true "Create transaction request"
// @Success 201 {object} dto.TransactionDataResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/transactions [post]
func (h *TransactionHandler) Create(c fiber.Ctx) error {
	userID, ok := middleware.AuthenticatedUserID(c)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	var request dto.CreateTransactionRequest
	if err := c.Bind().Body(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	transaction, err := h.transactionService.Create(c.Context(), services.CreateTransactionInput{
		UserID:      userID,
		CategoryID:  request.CategoryID,
		Amount:      request.Amount,
		Description: request.Description,
		Date:        request.Date,
		Type:        request.Type,
	})
	if errors.Is(err, services.ErrInvalidTransactionInput) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	if errors.Is(err, services.ErrTransactionCategoryNotFound) {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "category not found",
		})
	}
	if errors.Is(err, services.ErrTransactionCategoryTypeMismatch) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "category type does not match transaction type",
		})
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal server error",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"data": dto.NewTransactionResponse(*transaction),
	})
}

// List godoc
// @Summary List transactions
// @Description Lists transactions for the authenticated user with optional filters and pagination.
// @Tags Transactions
// @Produce json
// @Security BearerAuth
// @Param type query string false "Filter by transaction type: income or expense"
// @Param category_id query int false "Filter by category ID"
// @Param start_date query string false "Filter by start date, format: YYYY-MM-DD"
// @Param end_date query string false "Filter by end date, format: YYYY-MM-DD"
// @Param min_amount query string false "Filter by minimum amount"
// @Param max_amount query string false "Filter by maximum amount"
// @Param page query int false "Page number"
// @Param page_size query int false "Page size"
// @Success 200 {object} dto.TransactionListDataResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/transactions [get]
func (h *TransactionHandler) List(c fiber.Ctx) error {
	userID, ok := middleware.AuthenticatedUserID(c)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	request := dto.ListTransactionsRequest{
		Type:       c.Query("type"),
		CategoryID: c.Query("category_id"),
		StartDate:  c.Query("start_date"),
		EndDate:    c.Query("end_date"),
		MinAmount:  c.Query("min_amount"),
		MaxAmount:  c.Query("max_amount"),
		Page:       c.Query("page"),
		PageSize:   c.Query("page_size"),
	}

	result, err := h.transactionService.List(c.Context(), services.ListTransactionsInput{
		UserID:     userID,
		Type:       request.Type,
		CategoryID: request.CategoryID,
		StartDate:  request.StartDate,
		EndDate:    request.EndDate,
		MinAmount:  request.MinAmount,
		MaxAmount:  request.MaxAmount,
		Page:       request.Page,
		PageSize:   request.PageSize,
	})
	if errors.Is(err, services.ErrInvalidTransactionInput) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal server error",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"data": dto.NewTransactionResponses(result.Transactions),
		"meta": dto.PaginationMeta{
			Page:       result.Page,
			PageSize:   result.PageSize,
			Total:      result.Total,
			TotalPages: result.TotalPages,
		},
	})
}

// Update godoc
// @Summary Update a transaction
// @Description Updates an existing transaction that belongs to the authenticated user.
// @Tags Transactions
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Transaction ID"
// @Param request body dto.UpdateTransactionRequest true "Update transaction request"
// @Success 200 {object} dto.TransactionDataResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/transactions/{id} [put]
func (h *TransactionHandler) Update(c fiber.Ctx) error {
	userID, ok := middleware.AuthenticatedUserID(c)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	transactionID, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil || transactionID == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid transaction id",
		})
	}

	var request dto.UpdateTransactionRequest
	if err := c.Bind().Body(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	transaction, err := h.transactionService.Update(c.Context(), services.UpdateTransactionInput{
		UserID:        userID,
		TransactionID: transactionID,
		CategoryID:    request.CategoryID,
		Amount:        request.Amount,
		Description:   request.Description,
		Date:          request.Date,
		Type:          request.Type,
	})
	if errors.Is(err, services.ErrInvalidTransactionInput) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	if errors.Is(err, services.ErrTransactionNotFound) {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "transaction not found",
		})
	}
	if errors.Is(err, services.ErrTransactionCategoryNotFound) {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "category not found",
		})
	}
	if errors.Is(err, services.ErrTransactionCategoryTypeMismatch) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "category type does not match transaction type",
		})
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal server error",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"data": dto.NewTransactionResponse(*transaction),
	})
}

// Delete godoc
// @Summary Delete a transaction
// @Description Deletes an existing transaction that belongs to the authenticated user.
// @Tags Transactions
// @Produce json
// @Security BearerAuth
// @Param id path int true "Transaction ID"
// @Success 200 {object} dto.MessageResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/transactions/{id} [delete]
func (h *TransactionHandler) Delete(c fiber.Ctx) error {
	userID, ok := middleware.AuthenticatedUserID(c)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	transactionID, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil || transactionID == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid transaction id",
		})
	}

	err = h.transactionService.Delete(c.Context(), services.DeleteTransactionInput{
		UserID:        userID,
		TransactionID: transactionID,
	})
	if errors.Is(err, services.ErrInvalidTransactionInput) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	if errors.Is(err, services.ErrTransactionNotFound) {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "transaction not found",
		})
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal server error",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "transaction deleted successfully",
	})
}
