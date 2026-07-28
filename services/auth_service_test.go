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
	users             []models.User
	nextID            uint64
	createCalled      bool
	findByIDCalled    bool
	findByEmailCalled bool
}

func newFakeUserRepository(users ...models.User) *fakeUserRepository {
	repository := &fakeUserRepository{
		users:  make([]models.User, 0, len(users)),
		nextID: 1,
	}

	for _, user := range users {
		if user.ID == 0 {
			user.ID = repository.nextID
			repository.nextID++
		}
		if user.ID >= repository.nextID {
			repository.nextID = user.ID + 1
		}

		repository.users = append(repository.users, user)
	}

	return repository
}

func (r *fakeUserRepository) Create(ctx context.Context, user *models.User) error {
	r.createCalled = true
	user.ID = r.nextID
	r.nextID++

	r.users = append(r.users, *user)
	r.user = user

	return nil
}

func (r *fakeUserRepository) FindByID(ctx context.Context, id uint64) (*models.User, error) {
	r.findByIDCalled = true
	for index := range r.users {
		user := &r.users[index]
		if user.ID == id {
			return user, nil
		}
	}
	if r.user == nil {
		return nil, repositories.ErrUserNotFound
	}
	if r.user.ID != id {
		return nil, repositories.ErrUserNotFound
	}

	return r.user, nil
}

func (r *fakeUserRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	r.findByEmailCalled = true
	for index := range r.users {
		user := &r.users[index]
		if user.Email == email {
			return user, nil
		}
	}
	if r.user == nil {
		return nil, repositories.ErrUserNotFound
	}
	if r.user.Email != email {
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

func TestAuthService_Register(t *testing.T) {
	tests := []struct {
		name         string
		existingUser []models.User
		input        RegisterUserInput
		wantUser     *models.User
		wantErr      error
	}{
		{
			name: "registers valid user with normalized input and hashed password",
			input: RegisterUserInput{
				Name:     "  Murat Akdere  ",
				Email:    "  MURAT@example.com ",
				Password: "secret123",
				Age:      25,
			},
			wantUser: &models.User{
				Name:  "Murat Akdere",
				Email: "murat@example.com",
				Age:   25,
			},
		},
		{
			name: "rejects duplicate email",
			existingUser: []models.User{
				{
					BaseModel: models.BaseModel{ID: 10},
					Name:      "Murat",
					Email:     "murat@example.com",
					Age:       25,
				},
			},
			input: RegisterUserInput{
				Name:     "Murat",
				Email:    "murat@example.com",
				Password: "secret123",
				Age:      25,
			},
			wantErr: ErrEmailAlreadyExists,
		},
		{
			name: "rejects empty name",
			input: RegisterUserInput{
				Name:     "   ",
				Email:    "murat@example.com",
				Password: "secret123",
				Age:      25,
			},
			wantErr: ErrInvalidRegisterInput,
		},
		{
			name: "rejects invalid email",
			input: RegisterUserInput{
				Name:     "Murat",
				Email:    "bad-email",
				Password: "secret123",
				Age:      25,
			},
			wantErr: ErrInvalidRegisterInput,
		},
		{
			name: "rejects short password",
			input: RegisterUserInput{
				Name:     "Murat",
				Email:    "murat@example.com",
				Password: "short",
				Age:      25,
			},
			wantErr: ErrInvalidRegisterInput,
		},
		{
			name: "rejects negative age",
			input: RegisterUserInput{
				Name:     "Murat",
				Email:    "murat@example.com",
				Password: "secret123",
				Age:      -1,
			},
			wantErr: ErrInvalidRegisterInput,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repository := newFakeUserRepository(tt.existingUser...)
			service := NewAuthService(repository, nil, nil, 0, nil, 0, 0)

			user, err := service.Register(t.Context(), tt.input)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("expected error %v, got %v", tt.wantErr, err)
				}
				if repository.createCalled {
					t.Fatal("repository create should not be called when register fails")
				}

				return
			}

			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if user == nil {
				t.Fatal("expected user, got nil")
			}
			if !repository.createCalled {
				t.Fatal("repository create should be called")
			}
			if user.ID == 0 {
				t.Error("expected user ID to be assigned")
			}
			if user.Name != tt.wantUser.Name {
				t.Errorf("expected name %q, got %q", tt.wantUser.Name, user.Name)
			}
			if user.Email != tt.wantUser.Email {
				t.Errorf("expected email %q, got %q", tt.wantUser.Email, user.Email)
			}
			if user.Age != tt.wantUser.Age {
				t.Errorf("expected age %d, got %d", tt.wantUser.Age, user.Age)
			}
			if user.PasswordHash == "" {
				t.Fatal("password hash should not be empty")
			}
			if user.PasswordHash == tt.input.Password {
				t.Fatal("password should not be stored as plain text")
			}
			if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(tt.input.Password)); err != nil {
				t.Fatalf("password hash does not match input password: %v", err)
			}
		})
	}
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

func TestAuthServiceGetProfileReturnsNotFound(t *testing.T) {
	repository := &fakeUserRepository{}
	cache := &fakeProfileCache{}
	service := NewAuthService(repository, nil, cache, time.Minute, nil, 0, 0)

	_, err := service.GetProfile(t.Context(), 12)

	if !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("error = %v, want %v", err, ErrUserNotFound)
	}
	if !repository.findByIDCalled {
		t.Fatal("repository should be called on cache miss")
	}
	if cache.setCalled {
		t.Fatal("cache set should not be called when user is not found")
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

func TestAuthServiceLoginRecordsFailureForWrongPassword(t *testing.T) {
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

	_, err = service.Login(t.Context(), LoginUserInput{
		Email:    "murat@example.com",
		Password: "wrong-password",
	})

	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("error = %v, want %v", err, ErrInvalidCredentials)
	}
	if !limiter.recordFailureCalled {
		t.Fatal("record failure should be called for wrong password")
	}
	if limiter.resetCalled {
		t.Fatal("reset should not be called for wrong password")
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
