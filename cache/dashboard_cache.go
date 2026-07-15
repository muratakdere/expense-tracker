package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/muratakdere/expense-tracker/services"

	"github.com/redis/go-redis/v9"
)

type DashboardCache struct {
	redis *redis.Client
}

func NewDashboardCache(redisClient *RedisClient) *DashboardCache {
	return &DashboardCache{redis: redisClient.Client}
}

func (c *DashboardCache) Get(ctx context.Context, userID uint64) (services.DashboardResult, bool, error) {
	value, err := c.redis.Get(ctx, dashboardCacheKey(userID)).Result()
	if errors.Is(err, redis.Nil) {
		return services.DashboardResult{}, false, nil
	}
	if err != nil {
		return services.DashboardResult{}, false, fmt.Errorf("get dashboard cache: %w", err)
	}

	var dashboard services.DashboardResult
	if err := json.Unmarshal([]byte(value), &dashboard); err != nil {
		return services.DashboardResult{}, false, fmt.Errorf("unmarshal dashboard cache: %w", err)
	}

	return dashboard, true, nil
}

func (c *DashboardCache) Set(ctx context.Context, userID uint64, dashboard services.DashboardResult, ttl time.Duration) error {
	value, err := json.Marshal(dashboard)
	if err != nil {
		return fmt.Errorf("marshal dashboard cache: %w", err)
	}

	if err := c.redis.Set(ctx, dashboardCacheKey(userID), value, ttl).Err(); err != nil {
		return fmt.Errorf("set dashboard cache: %w", err)
	}

	return nil
}

func (c *DashboardCache) Delete(ctx context.Context, userID uint64) error {
	if err := c.redis.Del(ctx, dashboardCacheKey(userID)).Err(); err != nil {
		return fmt.Errorf("delete dashboard cache: %w", err)
	}

	return nil
}

func dashboardCacheKey(userID uint64) string {
	return fmt.Sprintf("dashboard:user:%d", userID)
}
