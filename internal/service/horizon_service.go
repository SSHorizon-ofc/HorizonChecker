package service

import (
	"context"
	"fmt"
	"time"

	"github.com/SSHorizon-ofc/HorizonChecker/internal/core/domain"
	"github.com/SSHorizon-ofc/HorizonChecker/internal/core/ports"
)

type HorizonService struct {
	subRepo   ports.SubscriberRepository
	epRepo    ports.EndpointRepository
	monitor   ports.TunnelMonitor
	cache     ports.CacheManager
}

func NewHorizonService(
	subRepo ports.SubscriberRepository,
	epRepo ports.EndpointRepository,
	monitor ports.TunnelMonitor,
	cache ports.CacheManager,
) *HorizonService {
	return &HorizonService{
		subRepo:   subRepo,
		epRepo:    epRepo,
		monitor:   monitor,
		cache:     cache,
	}
}

type SubscriberStatus struct {
	Username          string    `json:"username"`
	ExpiryDate        string    `json:"expiry_date"`
	ConnectionLimit   int       `json:"connection_limit"`
	ActiveConnections int       `json:"active_connections"`
	IsExpired         bool      `json:"is_expired"`
	TimeRemaining     string    `json:"time_remaining"`
}

func (s *HorizonService) CheckSubscriber(ctx context.Context, username string) (*SubscriberStatus, error) {
	cacheKey := fmt.Sprintf("sub_status:%s", username)
	if val, found := s.cache.Get(cacheKey); found {
		return val.(*SubscriberStatus), nil
	}

	sub, err := s.subRepo.GetByUsername(ctx, username)
	if err != nil {
		return nil, err
	}

	countKey := fmt.Sprintf("conn_count:%s", username)
	var activeConns int
	if val, found := s.cache.Get(countKey); found {
		activeConns = val.(int)
	} else {
		activeConns, err = s.monitor.CountActiveSessions(username)
		if err != nil {
			activeConns = 0
		}
		s.cache.Set(countKey, activeConns, 5*time.Second)
	}

	status := &SubscriberStatus{
		Username:          sub.Username,
		ExpiryDate:        sub.ExpiryDate.Format("02/01/2006"),
		ConnectionLimit:   sub.ConnectionLimit,
		ActiveConnections: activeConns,
		IsExpired:         sub.IsExpired(),
		TimeRemaining:     fmt.Sprintf("%d days", int(time.Until(sub.ExpiryDate).Hours()/24)),
	}

	s.cache.Set(cacheKey, status, 2*time.Second)

	return status, nil
}

func (s *HorizonService) RegisterEndpoint(ctx context.Context, id, username string) error {
	return s.epRepo.Save(ctx, &domain.Endpoint{ID: id, Owner: username})
}

func (s *HorizonService) GetEndpoints(ctx context.Context, username string) ([]*domain.Endpoint, error) {
	if username == "" {
		return s.epRepo.ListAll(ctx)
	}
	return s.epRepo.ListByOwner(ctx, username)
}

func (s *HorizonService) DeleteEndpoint(ctx context.Context, id string) error {
	return s.epRepo.Delete(ctx, id)
}
