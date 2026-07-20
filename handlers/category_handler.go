package handlers

import (
	"errors"
	"strconv"

	"github.com/muratakdere/expense-tracker/dto"
	"github.com/muratakdere/expense-tracker/middleware"
	"github.com/muratakdere/expense-tracker/services"

	"github.com/gofiber/fiber/v3"
)

type CategoryHandler struct {
	categoryService *services.CategoryService
}

func NewCategoryHandler(categoryService *services.CategoryService) *CategoryHandler {
	return &CategoryHandler{categoryService: categoryService}
}

// Create godoc
// @Summary Create a category
// @Description Creates an income or expense category for the authenticated user.
// @Tags Categories
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.CreateCategoryRequest true "Create category request"
// @Success 201 {object} dto.CategoryDataResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 409 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/categories [post]
func (h *CategoryHandler) Create(c fiber.Ctx) error {
	userID, ok := middleware.AuthenticatedUserID(c)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	var request dto.CreateCategoryRequest
	if err := c.Bind().Body(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	category, err := h.categoryService.Create(c.Context(), services.CreateCategoryInput{
		UserID: userID,
		Name:   request.Name,
		Type:   request.Type,
	})
	if errors.Is(err, services.ErrInvalidCategoryInput) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	if errors.Is(err, services.ErrCategoryAlreadyExists) {
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{
			"error": "category already exists",
		})
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal server error",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"data": dto.NewCategoryResponse(*category),
	})
}

// List godoc
// @Summary List categories
// @Description Lists all categories that belong to the authenticated user.
// @Tags Categories
// @Produce json
// @Security BearerAuth
// @Success 200 {object} dto.CategoryListDataResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/categories [get]
func (h *CategoryHandler) List(c fiber.Ctx) error {
	userID, ok := middleware.AuthenticatedUserID(c)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	categories, err := h.categoryService.List(c.Context(), userID)
	if errors.Is(err, services.ErrInvalidCategoryInput) {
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
		"data": dto.NewCategoryResponses(categories),
	})
}

// Update godoc
// @Summary Update a category
// @Description Updates an existing category that belongs to the authenticated user.
// @Tags Categories
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Category ID"
// @Param request body dto.UpdateCategoryRequest true "Update category request"
// @Success 200 {object} dto.CategoryDataResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 409 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/categories/{id} [put]
func (h *CategoryHandler) Update(c fiber.Ctx) error {
	userID, ok := middleware.AuthenticatedUserID(c)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	categoryID, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil || categoryID == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid category id",
		})
	}

	var request dto.UpdateCategoryRequest
	if err := c.Bind().Body(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	category, err := h.categoryService.Update(c.Context(), services.UpdateCategoryInput{
		UserID:     userID,
		CategoryID: categoryID,
		Name:       request.Name,
		Type:       request.Type,
	})
	if errors.Is(err, services.ErrInvalidCategoryInput) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	if errors.Is(err, services.ErrCategoryNotFound) {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "category not found",
		})
	}
	if errors.Is(err, services.ErrCategoryAlreadyExists) {
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{
			"error": "category already exists",
		})
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal server error",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"data": dto.NewCategoryResponse(*category),
	})
}

// Delete godoc
// @Summary Delete a category
// @Description Deletes an existing category that belongs to the authenticated user.
// @Tags Categories
// @Produce json
// @Security BearerAuth
// @Param id path int true "Category ID"
// @Success 204 "No Content"
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/categories/{id} [delete]
func (h *CategoryHandler) Delete(c fiber.Ctx) error {
	userID, ok := middleware.AuthenticatedUserID(c)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	categoryID, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil || categoryID == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid category id",
		})
	}

	err = h.categoryService.Delete(c.Context(), userID, categoryID)
	if errors.Is(err, services.ErrInvalidCategoryInput) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	if errors.Is(err, services.ErrCategoryNotFound) {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "category not found",
		})
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal server error",
		})
	}

	return c.SendStatus(fiber.StatusNoContent)
}
