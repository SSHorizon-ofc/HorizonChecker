package domain

import "time"

type Subscriber struct {
	ID              int       `json:"id"`
	Username        string    `json:"username"`
	ExpiryDate      time.Time `json:"expiry_date"`
	ConnectionLimit int       `json:"connection_limit"`
}

func (s *Subscriber) IsExpired() bool {
	return time.Now().After(s.ExpiryDate)
}

func (s *Subscriber) HasReachedLimit(currentConnections int) bool {
	return s.ConnectionLimit <= currentConnections
}
