package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/muratakdere/expense-tracker/models"

	"github.com/redis/go-redis/v9"
)

type ProfileCache struct {
	redis *redis.Client
}

type cachedProfile struct {
	ID        uint64    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Age       int       `json:"age"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func NewProfileCache(redisClient *RedisClient) *ProfileCache {
	return &ProfileCache{redis: redisClient.Client}
}

func (c *ProfileCache) Get(ctx context.Context, userID uint64) (*models.User, bool, error) {
	value, err := c.redis.Get(ctx, profileCacheKey(userID)).Result()
	if errors.Is(err, redis.Nil) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("get profile cache: %w", err)
	}

	var profile cachedProfile
	if err := json.Unmarshal([]byte(value), &profile); err != nil {
		return nil, false, fmt.Errorf("unmarshal profile cache: %w", err)
	}

	return &models.User{
		BaseModel: models.BaseModel{
			ID:        profile.ID,
			CreatedAt: profile.CreatedAt,
			UpdatedAt: profile.UpdatedAt,
		},
		Name:  profile.Name,
		Email: profile.Email,
		Age:   profile.Age,
	}, true, nil
}

func (c *ProfileCache) Set(ctx context.Context, userID uint64, user models.User, ttl time.Duration) error {
	profile := cachedProfile{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		Age:       user.Age,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}

	value, err := json.Marshal(profile)
	if err != nil {
		return fmt.Errorf("marshal profile cache: %w", err)
	}

	if err := c.redis.Set(ctx, profileCacheKey(userID), value, ttl).Err(); err != nil {
		return fmt.Errorf("set profile cache: %w", err)
	}

	return nil
}

func (c *ProfileCache) Delete(ctx context.Context, userID uint64) error {
	if err := c.redis.Del(ctx, profileCacheKey(userID)).Err(); err != nil {
		return fmt.Errorf("delete profile cache: %w", err)
	}

	return nil
}

func profileCacheKey(userID uint64) string {
	return fmt.Sprintf("profile:user:%d", userID)
}
