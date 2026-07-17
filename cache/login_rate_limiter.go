package cache

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type LoginRateLimiter struct {
	redis *redis.Client
}

func NewLoginRateLimiter(redisClient *RedisClient) *LoginRateLimiter {
	return &LoginRateLimiter{redis: redisClient.Client}
}

func (l *LoginRateLimiter) IsBlocked(ctx context.Context, email string, maxAttempts int) (bool, error) {
	attempts, err := l.redis.Get(ctx, loginRateLimitKey(email)).Int()
	if errors.Is(err, redis.Nil) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("get login rate limit counter: %w", err)
	}

	return attempts >= maxAttempts, nil
}

func (l *LoginRateLimiter) RecordFailure(ctx context.Context, email string, window time.Duration) error {
	key := loginRateLimitKey(email)

	attempts, err := l.redis.Incr(ctx, key).Result()
	if err != nil {
		return fmt.Errorf("increment login rate limit counter: %w", err)
	}

	if attempts == 1 {
		if err := l.redis.Expire(ctx, key, window).Err(); err != nil {
			return fmt.Errorf("expire login rate limit counter: %w", err)
		}
	}

	return nil
}

func (l *LoginRateLimiter) Reset(ctx context.Context, email string) error {
	if err := l.redis.Del(ctx, loginRateLimitKey(email)).Err(); err != nil {
		return fmt.Errorf("reset login rate limit counter: %w", err)
	}

	return nil
}

func loginRateLimitKey(email string) string {
	return fmt.Sprintf("login:failed:email:%s", email)
}
