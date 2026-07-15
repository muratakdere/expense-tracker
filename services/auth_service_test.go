package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/muratakdere/expense-tracker/models"
)

type fakeUserRepository struct {
	user           *models.User
	findByIDCalled bool
}

func (r *fakeUserRepository) Create(ctx context.Context, user *models.User) error {
	return nil
}

func (r *fakeUserRepository) FindByID(ctx context.Context, id uint64) (*models.User, error) {
	r.findByIDCalled = true
	if r.user == nil {
		return nil, ErrUserNotFound
	}

	return r.user, nil
}

func (r *fakeUserRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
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
	service := NewAuthService(repository, nil, cache, time.Minute)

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
	service := NewAuthService(repository, nil, cache, time.Minute)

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
