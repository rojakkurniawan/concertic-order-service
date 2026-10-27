package session

import (
	"context"
	"fmt"

	"github.com/rojakkurniawan/concertic-order-service/internal/repo"
	"github.com/rojakkurniawan/concertic-order-service/pkg/redis"
)

const _keyPrefix = "auth:blacklist:session:"

// Repo reads authentication revocation state from the auth Redis instance.
type Repo struct {
	*redis.Redis
}

func New(r *redis.Redis) repo.SessionRepo {
	return &Repo{r}
}

func (r *Repo) IsBlacklisted(ctx context.Context, sessionID string) (bool, error) {
	if sessionID == "" {
		return false, fmt.Errorf("session.Repo.IsBlacklisted: session ID must not be empty")
	}

	exists, err := r.Client.Exists(ctx, _keyPrefix+sessionID).Result()
	if err != nil {
		return false, fmt.Errorf("session.Repo.IsBlacklisted: r.Client.Exists: %w", err)
	}

	return exists == 1, nil
}
