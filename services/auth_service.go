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
	User        *models.User
	AccessToken string
}

type ProfileCache interface {
	Get(ctx context.Context, userID uint64) (*models.User, bool, error)
	Set(ctx context.Context, userID uint64, user models.User, ttl time.Duration) error
	Delete(ctx context.Context, userID uint64) error
}

type AuthService struct {
	users           repositories.UserRepository
	jwtManager      *utils.JWTManager
	profileCache    ProfileCache
	profileCacheTTL time.Duration
}

func NewAuthService(users repositories.UserRepository, jwtManager *utils.JWTManager, profileCache ProfileCache, profileCacheTTL time.Duration) *AuthService {
	return &AuthService{
		users:           users,
		jwtManager:      jwtManager,
		profileCache:    profileCache,
		profileCacheTTL: profileCacheTTL,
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

	user, err := s.users.FindByEmail(ctx, normalizedInput.Email)
	if errors.Is(err, repositories.ErrUserNotFound) {
		return nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, fmt.Errorf("find user by email: %w", err)
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(normalizedInput.Password))
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	accessToken, err := s.jwtManager.GenerateAccessToken(user.ID)
	if err != nil {
		return nil, fmt.Errorf("generate access token: %w", err)
	}

	return &LoginResult{
		User:        user,
		AccessToken: accessToken,
	}, nil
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
