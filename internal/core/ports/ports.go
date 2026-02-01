package ports

import (
	"context"
	"time"

	"github.com/SSHorizon-ofc/HorizonChecker/internal/core/domain"
)

type SubscriberRepository interface {
	GetByUsername(ctx context.Context, username string) (*domain.Subscriber, error)
}

type EndpointRepository interface {
	Save(ctx context.Context, endpoint *domain.Endpoint) error
	Delete(ctx context.Context, id string) error
	DeleteByOwner(ctx context.Context, owner string) error
	ListByOwner(ctx context.Context, owner string) ([]*domain.Endpoint, error)
	ListAll(ctx context.Context) ([]*domain.Endpoint, error)
	CountByOwner(ctx context.Context, owner string) (int, error)
}

type TunnelMonitor interface {
	CountActiveSessions(username string) (int, error)
}

type CacheManager interface {
	Set(key string, value interface{}, ttl time.Duration)
	Get(key string) (interface{}, bool)
	Delete(key string)
}
