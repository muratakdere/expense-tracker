package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/muratakdere/expense-tracker/config"
	"github.com/muratakdere/expense-tracker/models"
	"github.com/muratakdere/expense-tracker/repositories"
	"github.com/muratakdere/expense-tracker/utils"

	"golang.org/x/crypto/bcrypt"
)

type fakeUserRepository struct {
	user              *models.User
	findByIDCalled    bool
	findByEmailCalled bool
}

func (r *fakeUserRepository) Create(ctx context.Context, user *models.User) error {
	return nil
}

func (r *fakeUserRepository) FindByID(ctx context.Context, id uint64) (*models.User, error) {
	r.findByIDCalled = true
	if r.user == nil {
		return nil, repositories.ErrUserNotFound
	}

	return r.user, nil
}

func (r *fakeUserRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	r.findByEmailCalled = true
	if r.user == nil {
		return nil, repositories.ErrUserNotFound
	}

	return r.user, nil
}

type fakeProfileCache struct {
	user      *models.User
	found     bool
	setCalled bool
}

func (c *fakeProfileCache) Get(ctx context.Context, userID uint64) (*models.User, bool, error) {
	return c.user, c.found, nil
}

func (c *fakeProfileCache) Set(ctx context.Context, userID uint64, user models.User, ttl time.Duration) error {
	c.setCalled = true
	return nil
}

func (c *fakeProfileCache) Delete(ctx context.Context, userID uint64) error {
	return nil
}

type fakeLoginRateLimiter struct {
	blocked             bool
	recordFailureCalled bool
	resetCalled         bool
}

func (l *fakeLoginRateLimiter) IsBlocked(ctx context.Context, email string, maxAttempts int) (bool, error) {
	return l.blocked, nil
}

func (l *fakeLoginRateLimiter) RecordFailure(ctx context.Context, email string, window time.Duration) error {
	l.recordFailureCalled = true
	return nil
}

func (l *fakeLoginRateLimiter) Reset(ctx context.Context, email string) error {
	l.resetCalled = true
	return nil
}

func TestNormalizeAndValidateLoginInput(t *testing.T) {
	tests := []struct {
		name    string
		input   LoginUserInput
		want    LoginUserInput
		wantErr error
	}{
		{
			name: "valid input is normalized",
			input: LoginUserInput{
				Email:    "  MURAT@example.com ",
				Password: "secret123",
			},
			want: LoginUserInput{
				Email:    "murat@example.com",
				Password: "secret123",
			},
		},
		{
			name: "invalid email",
			input: LoginUserInput{
				Email:    "bad-email",
				Password: "secret123",
			},
			wantErr: ErrInvalidLoginInput,
		},
		{
			name: "empty password",
			input: LoginUserInput{
				Email:    "murat@example.com",
				Password: "",
			},
			wantErr: ErrInvalidLoginInput,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := normalizeAndValidateLoginInput(tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if err != nil {
				return
			}
			if got != tt.want {
				t.Fatalf("input = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestAuthServiceGetProfileReturnsCachedUser(t *testing.T) {
	repository := &fakeUserRepository{}
	cache := &fakeProfileCache{
		found: true,
		user: &models.User{
			BaseModel: models.BaseModel{ID: 12},
			Name:      "Murat",
			Email:     "murat@example.com",
			Age:       25,
		},
	}
	service := NewAuthService(repository, nil, cache, time.Minute, nil, 0, 0)

	got, err := service.GetProfile(t.Context(), 12)
	if err != nil {
		t.Fatalf("error = %v, want nil", err)
	}
	if got.ID != 12 || got.Email != "murat@example.com" {
		t.Fatalf("user = %+v", got)
	}
	if repository.findByIDCalled {
		t.Fatal("repository should not be called on cache hit")
	}
	if cache.setCalled {
		t.Fatal("cache set should not be called on cache hit")
	}
}

func TestAuthServiceGetProfileCachesDatabaseUser(t *testing.T) {
	repository := &fakeUserRepository{
		user: &models.User{
			BaseModel: models.BaseModel{ID: 12},
			Name:      "Murat",
			Email:     "murat@example.com",
			Age:       25,
		},
	}
	cache := &fakeProfileCache{}
	service := NewAuthService(repository, nil, cache, time.Minute, nil, 0, 0)

	got, err := service.GetProfile(t.Context(), 12)
	if err != nil {
		t.Fatalf("error = %v, want nil", err)
	}
	if got.ID != 12 || got.Email != "murat@example.com" {
		t.Fatalf("user = %+v", got)
	}
	if !repository.findByIDCalled {
		t.Fatal("repository should be called on cache miss")
	}
	if !cache.setCalled {
		t.Fatal("cache set should be called on cache miss")
	}
}

func TestAuthServiceLoginRejectsBlockedEmail(t *testing.T) {
	repository := &fakeUserRepository{}
	limiter := &fakeLoginRateLimiter{blocked: true}
	service := NewAuthService(repository, nil, nil, 0, limiter, 5, time.Minute)

	_, err := service.Login(t.Context(), LoginUserInput{
		Email:    "murat@example.com",
		Password: "secret123",
	})
	if !errors.Is(err, ErrTooManyLoginAttempts) {
		t.Fatalf("error = %v, want %v", err, ErrTooManyLoginAttempts)
	}
	if repository.findByEmailCalled {
		t.Fatal("repository should not be called when login is blocked")
	}
}

func TestAuthServiceLoginRecordsFailureForInvalidCredentials(t *testing.T) {
	repository := &fakeUserRepository{}
	limiter := &fakeLoginRateLimiter{}
	service := NewAuthService(repository, nil, nil, 0, limiter, 5, time.Minute)

	_, err := service.Login(t.Context(), LoginUserInput{
		Email:    "missing@example.com",
		Password: "secret123",
	})
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("error = %v, want %v", err, ErrInvalidCredentials)
	}
	if !limiter.recordFailureCalled {
		t.Fatal("record failure should be called for invalid credentials")
	}
}

func TestAuthServiceLoginResetsFailuresOnSuccess(t *testing.T) {
	passwordHash, err := bcrypt.GenerateFromPassword([]byte("secret123"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	repository := &fakeUserRepository{
		user: &models.User{
			BaseModel:    models.BaseModel{ID: 12},
			Email:        "murat@example.com",
			PasswordHash: string(passwordHash),
		},
	}
	limiter := &fakeLoginRateLimiter{}
	jwtManager := utils.NewJWTManager(config.JWTConfig{
		Secret:         "test-secret",
		AccessTokenTTL: time.Minute,
	})
	service := NewAuthService(repository, jwtManager, nil, 0, limiter, 5, time.Minute)

	result, err := service.Login(t.Context(), LoginUserInput{
		Email:    "murat@example.com",
		Password: "secret123",
	})
	if err != nil {
		t.Fatalf("error = %v, want nil", err)
	}
	if result.AccessToken == "" {
		t.Fatal("access token should not be empty")
	}
	if !limiter.resetCalled {
		t.Fatal("reset should be called after successful login")
	}
}
