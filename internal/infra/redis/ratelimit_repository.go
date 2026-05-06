package redis

import (
	"context"
	"fmt"
	"time"

	domainRL "github.com/mathcerq/rate-limiter/internal/domain/ratelimit"
	"github.com/redis/go-redis/v9"
)

type rateLimitRepository struct {
	client *redis.Client
}

func NewRateLimitRepository(client *redis.Client) domainRL.Repository {
	return &rateLimitRepository{client: client}
}

func (r *rateLimitRepository) LogRequest(ctx context.Context, key string, timestamp time.Time) error {
	score := float64(timestamp.UnixNano())
	return r.client.ZAdd(ctx, key, redis.Z{
		Score:  score,
		Member: score,
	}).Err()
}

func (r *rateLimitRepository) CountRequests(ctx context.Context, key string, windowStart time.Time) (int, error) {
	count, err := r.client.ZCount(ctx, key,
		fmt.Sprintf("%d", windowStart.UnixNano()),
		"+inf",
	).Result()
	return int(count), err
}

func (r *rateLimitRepository) Cleanup(ctx context.Context, key string, windowStart time.Time) error {
	return r.client.ZRemRangeByScore(ctx, key,
		"-inf",
		fmt.Sprintf("%d", windowStart.UnixNano()-1),
	).Err()
}
