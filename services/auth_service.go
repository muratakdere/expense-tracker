package services

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"github.com/muratakdere/expense-tracker/models"
	"github.com/muratakdere/expense-tracker/repositories"
	"github.com/muratakdere/expense-tracker/utils"

	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidRegisterInput = errors.New("invalid register input")
	ErrInvalidLoginInput    = errors.New("invalid login input")
	ErrEmailAlreadyExists   = errors.New("email already exists")
	ErrInvalidCredentials   = errors.New("invalid credentials")
	ErrUserNotFound         = errors.New("user not found")
	ErrTooManyLoginAttempts = errors.New("too many login attempts")
	ErrInvalidRefreshToken  = errors.New("invalid refresh token")
)

type RegisterUserInput struct {
	Name     string
	Email    string
	Password string
	Age      int
}

type LoginUserInput struct {
	Email    string
	Password string
}

type LoginResult struct {
	User         *models.User
	AccessToken  string
	RefreshToken string
}

type RefreshTokenInput struct {
	RefreshToken string
}

type RefreshResult struct {
	AccessToken  string
	RefreshToken string
}

type LogoutInput struct {
	RefreshToken string
}

type ProfileCache interface {
	Get(ctx context.Context, userID uint64) (*models.User, bool, error)
	Set(ctx context.Context, userID uint64, user models.User, ttl time.Duration) error
	Delete(ctx context.Context, userID uint64) error
}

type LoginRateLimiter interface {
	IsBlocked(ctx context.Context, email string, maxAttempts int) (bool, error)
	RecordFailure(ctx context.Context, email string, window time.Duration) error
	Reset(ctx context.Context, email string) error
}

type AuthService struct {
	users                     repositories.UserRepository
	refreshTokens             repositories.RefreshTokenRepository
	jwtManager                *utils.JWTManager
	refreshTokenTTL           time.Duration
	profileCache              ProfileCache
	profileCacheTTL           time.Duration
	loginRateLimiter          LoginRateLimiter
	loginRateLimitMaxAttempts int
	loginRateLimitWindow      time.Duration
}

func NewAuthService(
	users repositories.UserRepository,
	refreshTokens repositories.RefreshTokenRepository,
	jwtManager *utils.JWTManager,
	refreshTokenTTL time.Duration,
	profileCache ProfileCache,
	profileCacheTTL time.Duration,
	loginRateLimiter LoginRateLimiter,
	loginRateLimitMaxAttempts int,
	loginRateLimitWindow time.Duration,
) *AuthService {
	return &AuthService{
		users:                     users,
		refreshTokens:             refreshTokens,
		jwtManager:                jwtManager,
		refreshTokenTTL:           refreshTokenTTL,
		profileCache:              profileCache,
		profileCacheTTL:           profileCacheTTL,
		loginRateLimiter:          loginRateLimiter,
		loginRateLimitMaxAttempts: loginRateLimitMaxAttempts,
		loginRateLimitWindow:      loginRateLimitWindow,
	}
}

func (s *AuthService) Register(ctx context.Context, input RegisterUserInput) (*models.User, error) {
	normalizedInput, err := normalizeAndValidateRegisterInput(input)
	if err != nil {
		return nil, err
	}

	existingUser, err := s.users.FindByEmail(ctx, normalizedInput.Email)
	if err != nil && !errors.Is(err, repositories.ErrUserNotFound) {
		return nil, fmt.Errorf("find user by email: %w", err)
	}
	if existingUser != nil {
		return nil, ErrEmailAlreadyExists
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(normalizedInput.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	user := &models.User{
		Name:         normalizedInput.Name,
		Email:        normalizedInput.Email,
		PasswordHash: string(passwordHash),
		Age:          normalizedInput.Age,
	}

	if err := s.users.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}

	return user, nil
}

func (s *AuthService) Login(ctx context.Context, input LoginUserInput) (*LoginResult, error) {
	normalizedInput, err := normalizeAndValidateLoginInput(input)
	if err != nil {
		return nil, err
	}

	if s.isLoginBlocked(ctx, normalizedInput.Email) {
		return nil, ErrTooManyLoginAttempts
	}

	user, err := s.users.FindByEmail(ctx, normalizedInput.Email)
	if errors.Is(err, repositories.ErrUserNotFound) {
		s.recordFailedLogin(ctx, normalizedInput.Email)
		return nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, fmt.Errorf("find user by email: %w", err)
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(normalizedInput.Password))
	if err != nil {
		s.recordFailedLogin(ctx, normalizedInput.Email)
		return nil, ErrInvalidCredentials
	}

	accessToken, err := s.jwtManager.GenerateAccessToken(user.ID)
	if err != nil {
		return nil, fmt.Errorf("generate access token: %w", err)
	}

	refreshToken, err := s.createRefreshToken(ctx, user.ID, time.Now())
	if err != nil {
		return nil, err
	}

	s.resetFailedLogin(ctx, normalizedInput.Email)

	return &LoginResult{
		User:         user,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (s *AuthService) Refresh(ctx context.Context, input RefreshTokenInput) (*RefreshResult, error) {
	normalizedInput, err := normalizeAndValidateRefreshTokenInput(input.RefreshToken)
	if err != nil {
		return nil, err
	}

	now := time.Now()

	newRefreshToken, err := utils.GenerateRefreshToken()
	if err != nil {
		return nil, fmt.Errorf("generate refresh token: %w", err)
	}

	oldTokenHash := utils.HashRefreshToken(normalizedInput)
	newTokenHash := utils.HashRefreshToken(newRefreshToken)

	oldRefreshToken, err := s.refreshTokens.Rotate(ctx, oldTokenHash, newTokenHash, now.Add(s.refreshTokenTTL), now)
	if errors.Is(err, repositories.ErrRefreshTokenNotFound) {
		return nil, ErrInvalidRefreshToken
	}
	if err != nil {
		return nil, fmt.Errorf("rotate refresh token: %w", err)
	}

	accessToken, err := s.jwtManager.GenerateAccessToken(oldRefreshToken.UserID)
	if err != nil {
		return nil, fmt.Errorf("generate access token: %w", err)
	}

	return &RefreshResult{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
	}, nil
}

func (s *AuthService) Logout(ctx context.Context, input LogoutInput) error {
	refreshToken, err := normalizeAndValidateRefreshTokenInput(input.RefreshToken)
	if err != nil {
		return err
	}

	tokenHash := utils.HashRefreshToken(refreshToken)
	err = s.refreshTokens.Revoke(ctx, tokenHash, time.Now())
	if errors.Is(err, repositories.ErrRefreshTokenNotFound) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("revoke refresh token: %w", err)
	}

	return nil
}

func (s *AuthService) createRefreshToken(ctx context.Context, userID uint64, now time.Time) (string, error) {
	refreshToken, err := utils.GenerateRefreshToken()
	if err != nil {
		return "", fmt.Errorf("generate refresh token: %w", err)
	}

	tokenHash := utils.HashRefreshToken(refreshToken)
	model := &models.RefreshToken{
		UserID:    userID,
		TokenHash: tokenHash,
		ExpiresAt: now.Add(s.refreshTokenTTL),
	}

	if err := s.refreshTokens.Create(ctx, model); err != nil {
		return "", fmt.Errorf("create refresh token: %w", err)
	}

	return refreshToken, nil
}

func (s *AuthService) isLoginBlocked(ctx context.Context, email string) bool {
	if s.loginRateLimiter == nil {
		return false
	}

	blocked, err := s.loginRateLimiter.IsBlocked(ctx, email, s.loginRateLimitMaxAttempts)
	return err == nil && blocked
}

func (s *AuthService) recordFailedLogin(ctx context.Context, email string) {
	if s.loginRateLimiter == nil {
		return
	}

	_ = s.loginRateLimiter.RecordFailure(ctx, email, s.loginRateLimitWindow)
}

func (s *AuthService) resetFailedLogin(ctx context.Context, email string) {
	if s.loginRateLimiter == nil {
		return
	}

	_ = s.loginRateLimiter.Reset(ctx, email)
}

func (s *AuthService) GetProfile(ctx context.Context, userID uint64) (*models.User, error) {
	if s.profileCache != nil {
		user, found, err := s.profileCache.Get(ctx, userID)
		if err == nil && found {
			return user, nil
		}
	}

	user, err := s.users.FindByID(ctx, userID)
	if errors.Is(err, repositories.ErrUserNotFound) {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find user by id: %w", err)
	}

	if s.profileCache != nil {
		_ = s.profileCache.Set(ctx, userID, *user, s.profileCacheTTL)
	}

	return user, nil
}

func normalizeAndValidateRegisterInput(input RegisterUserInput) (RegisterUserInput, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))

	if input.Name == "" {
		return RegisterUserInput{}, fmt.Errorf("%w: name is required", ErrInvalidRegisterInput)
	}
	if len(input.Name) > 100 {
		return RegisterUserInput{}, fmt.Errorf("%w: name must be at most 100 characters", ErrInvalidRegisterInput)
	}
	if _, err := mail.ParseAddress(input.Email); err != nil {
		return RegisterUserInput{}, fmt.Errorf("%w: email is invalid", ErrInvalidRegisterInput)
	}
	if len(input.Email) > 255 {
		return RegisterUserInput{}, fmt.Errorf("%w: email must be at most 255 characters", ErrInvalidRegisterInput)
	}
	if len(input.Password) < 8 {
		return RegisterUserInput{}, fmt.Errorf("%w: password must be at least 8 characters", ErrInvalidRegisterInput)
	}
	if input.Age < 0 {
		return RegisterUserInput{}, fmt.Errorf("%w: age cannot be negative", ErrInvalidRegisterInput)
	}

	return input, nil
}

func normalizeAndValidateLoginInput(input LoginUserInput) (LoginUserInput, error) {
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))

	if _, err := mail.ParseAddress(input.Email); err != nil {
		return LoginUserInput{}, fmt.Errorf("%w: email is invalid", ErrInvalidLoginInput)
	}
	if input.Password == "" {
		return LoginUserInput{}, fmt.Errorf("%w: password is required", ErrInvalidLoginInput)
	}

	return input, nil
}

func normalizeAndValidateRefreshTokenInput(refreshToken string) (string, error) {
	refreshToken = strings.TrimSpace(refreshToken)
	if refreshToken == "" {
		return "", fmt.Errorf("%w: refresh_token is required", ErrInvalidRefreshToken)
	}

	return refreshToken, nil
}
