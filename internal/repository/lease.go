package repository

import (
	"errors"
	"time"
)

var ErrFenced = errors.New("fencing token rejected")

func (l Lease) Valid(now time.Time) bool { return l.ID != "" && now.Before(l.ExpiresAt) }
func (l Lease) Remaining(now time.Time) time.Duration {
	if !l.Valid(now) {
		return 0
	}
	return time.Until(l.ExpiresAt)
}
func (s *Store) RenewLease(exec, id string, fence uint64, ttl time.Duration, now time.Time) (Lease, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	old, ok := s.leases[exec]
	if !ok || old.ID != id || old.Fence != fence || !old.Valid(now) {
		return Lease{}, ErrFenced
	}
	old.ExpiresAt = now.Add(ttl)
	s.leases[exec] = old
	return old, nil
}
func (s *Store) ReleaseLease(exec, id string, fence uint64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	old, ok := s.leases[exec]
	if !ok || old.ID != id || old.Fence != fence {
		return false
	}
	delete(s.leases, exec)
	return true
}
