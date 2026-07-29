package handlers

import (
	"errors"

	"github.com/muratakdere/expense-tracker/dto"
	"github.com/muratakdere/expense-tracker/middleware"
	"github.com/muratakdere/expense-tracker/services"

	"github.com/gofiber/fiber/v3"
)

type AuthHandler struct {
	authService *services.AuthService
}

func NewAuthHandler(authService *services.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

// Register godoc
// @Summary Register a new user
// @Description Creates a new user account with name, email, password, and age.
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.RegisterRequest true "Register request"
// @Success 201 {object} dto.UserDataResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 409 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/auth/register [post]
func (h *AuthHandler) Register(c fiber.Ctx) error {
	var request dto.RegisterRequest
	if err := c.Bind().Body(&request); err != nil {
		return errorResponse(c, fiber.StatusBadRequest, "invalid request body")
	}

	user, err := h.authService.Register(c.Context(), services.RegisterUserInput{
		Name:     request.Name,
		Email:    request.Email,
		Password: request.Password,
		Age:      request.Age,
	})
	if errors.Is(err, services.ErrInvalidRegisterInput) {
		return errorResponse(c, fiber.StatusBadRequest, err.Error())
	}
	if errors.Is(err, services.ErrEmailAlreadyExists) {
		return errorResponse(c, fiber.StatusConflict, "email already exists")
	}
	if err != nil {
		return errorResponse(c, fiber.StatusInternalServerError, "internal server error")
	}

	return dataResponse(c, fiber.StatusCreated, dto.NewUserResponse(*user))
}

// Login godoc
// @Summary Login
// @Description Authenticates a user with email and password, then returns an access token and a refresh token.
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.LoginRequest true "Login request"
// @Success 200 {object} dto.LoginDataResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 429 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/auth/login [post]
func (h *AuthHandler) Login(c fiber.Ctx) error {
	var request dto.LoginRequest
	if err := c.Bind().Body(&request); err != nil {
		return errorResponse(c, fiber.StatusBadRequest, "invalid request body")
	}

	result, err := h.authService.Login(c.Context(), services.LoginUserInput{
		Email:    request.Email,
		Password: request.Password,
	})
	if errors.Is(err, services.ErrInvalidLoginInput) {
		return errorResponse(c, fiber.StatusBadRequest, err.Error())
	}
	if errors.Is(err, services.ErrInvalidCredentials) {
		return errorResponse(c, fiber.StatusUnauthorized, "invalid credentials")
	}
	if errors.Is(err, services.ErrTooManyLoginAttempts) {
		return errorResponse(c, fiber.StatusTooManyRequests, "too many login attempts, please try again later")
	}
	if err != nil {
		return errorResponse(c, fiber.StatusInternalServerError, "internal server error")
	}

	return dataResponse(c, fiber.StatusOK, dto.NewLoginResponse(*result.User, result.AccessToken, result.RefreshToken))
}

// Refresh godoc
// @Summary Refresh access token
// @Description Rotates a valid refresh token and returns a new access token and refresh token.
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.RefreshTokenRequest true "Refresh token request"
// @Success 200 {object} dto.RefreshTokenDataResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/auth/refresh [post]
func (h *AuthHandler) Refresh(c fiber.Ctx) error {
	var request dto.RefreshTokenRequest
	if err := c.Bind().Body(&request); err != nil {
		return errorResponse(c, fiber.StatusBadRequest, "invalid request body")
	}

	result, err := h.authService.Refresh(c.Context(), services.RefreshTokenInput{
		RefreshToken: request.RefreshToken,
	})
	if errors.Is(err, services.ErrInvalidRefreshToken) {
		return errorResponse(c, fiber.StatusUnauthorized, "invalid refresh token")
	}
	if err != nil {
		return errorResponse(c, fiber.StatusInternalServerError, "internal server error")
	}

	return dataResponse(c, fiber.StatusOK, dto.NewRefreshTokenResponse(result.AccessToken, result.RefreshToken))
}

// Logout godoc
// @Summary Logout
// @Description Revokes a refresh token so it can no longer be used.
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.LogoutRequest true "Logout request"
// @Success 204
// @Failure 400 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/auth/logout [post]
func (h *AuthHandler) Logout(c fiber.Ctx) error {
	var request dto.LogoutRequest
	if err := c.Bind().Body(&request); err != nil {
		return errorResponse(c, fiber.StatusBadRequest, "invalid request body")
	}

	err := h.authService.Logout(c.Context(), services.LogoutInput{
		RefreshToken: request.RefreshToken,
	})
	if errors.Is(err, services.ErrInvalidRefreshToken) {
		return errorResponse(c, fiber.StatusBadRequest, err.Error())
	}
	if err != nil {
		return errorResponse(c, fiber.StatusInternalServerError, "internal server error")
	}

	return c.SendStatus(fiber.StatusNoContent)
}

// Profile godoc
// @Summary Get authenticated user profile
// @Description Returns the profile information of the authenticated user.
// @Tags Auth
// @Produce json
// @Security BearerAuth
// @Success 200 {object} dto.UserDataResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/profile [get]
func (h *AuthHandler) Profile(c fiber.Ctx) error {
	userID, ok := middleware.AuthenticatedUserID(c)
	if !ok {
		return errorResponse(c, fiber.StatusUnauthorized, "unauthorized")
	}

	user, err := h.authService.GetProfile(c.Context(), userID)
	if errors.Is(err, services.ErrUserNotFound) {
		return errorResponse(c, fiber.StatusNotFound, "user not found")
	}
	if err != nil {
		return errorResponse(c, fiber.StatusInternalServerError, "internal server error")
	}

	return dataResponse(c, fiber.StatusOK, dto.NewUserResponse(*user))
}
