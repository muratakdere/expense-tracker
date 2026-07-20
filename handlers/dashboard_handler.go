package handlers

import (
	"errors"

	"github.com/muratakdere/expense-tracker/dto"
	"github.com/muratakdere/expense-tracker/middleware"
	"github.com/muratakdere/expense-tracker/services"

	"github.com/gofiber/fiber/v3"
)

type DashboardHandler struct {
	dashboardService *services.DashboardService
}

func NewDashboardHandler(dashboardService *services.DashboardService) *DashboardHandler {
	return &DashboardHandler{dashboardService: dashboardService}
}

// Get godoc
// @Summary Get dashboard
// @Description Returns financial dashboard summary for the authenticated user. The result is cached in Redis for faster repeated reads.
// @Tags Dashboard
// @Produce json
// @Security BearerAuth
// @Success 200 {object} dto.DashboardDataResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/dashboard [get]
func (h *DashboardHandler) Get(c fiber.Ctx) error {
	userID, ok := middleware.AuthenticatedUserID(c)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	dashboard, err := h.dashboardService.Get(c.Context(), userID)
	if errors.Is(err, services.ErrInvalidDashboardInput) {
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
		"data": newDashboardResponse(dashboard),
	})
}

func newDashboardResponse(dashboard services.DashboardResult) dto.DashboardResponse {
	return dto.DashboardResponse{
		TotalIncome:        dashboard.TotalIncome.StringFixed(2),
		TotalExpense:       dashboard.TotalExpense.StringFixed(2),
		NetBalance:         dashboard.NetBalance.StringFixed(2),
		RecentTransactions: dto.NewTransactionResponses(dashboard.RecentTransactions),
		ExpenseByCategory:  newCategoryExpenseResponses(dashboard.ExpenseByCategory),
		MonthlySummary:     newMonthlySummaryResponses(dashboard.MonthlySummary),
	}
}

func newCategoryExpenseResponses(items []services.DashboardCategoryExpenseResult) []dto.CategoryExpenseResponse {
	responses := make([]dto.CategoryExpenseResponse, 0, len(items))

	for _, item := range items {
		responses = append(responses, dto.CategoryExpenseResponse{
			CategoryID:   item.CategoryID,
			CategoryName: item.CategoryName,
			Total:        item.Total.StringFixed(2),
		})
	}

	return responses
}

func newMonthlySummaryResponses(items []services.DashboardMonthlySummaryResult) []dto.MonthlySummaryResponse {
	responses := make([]dto.MonthlySummaryResponse, 0, len(items))

	for _, item := range items {
		responses = append(responses, dto.MonthlySummaryResponse{
			Month:   item.Month,
			Income:  item.Income.StringFixed(2),
			Expense: item.Expense.StringFixed(2),
			Net:     item.Net.StringFixed(2),
		})
	}

	return responses
}
