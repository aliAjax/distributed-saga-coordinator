package repository

import (
	"example.com/saga-coordinator/internal/domain"
	"sync"
	"time"
)

type Store struct {
	mu     sync.RWMutex
	defs   map[string]domain.Definition
	execs  map[string]*domain.Execution
	idem   map[string]string
	leases map[string]Lease
}
type Lease struct {
	ID          string
	ExecutionID string
	ExpiresAt   time.Time
	Fence       uint64
}

func New() *Store {
	return &Store{defs: map[string]domain.Definition{}, execs: map[string]*domain.Execution{}, idem: map[string]string{}, leases: map[string]Lease{}}
}
func (s *Store) PutDefinition(d domain.Definition) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.defs[d.ID] = d
}
func (s *Store) GetDefinition(id string) (domain.Definition, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	d, ok := s.defs[id]
	return d, ok
}
func (s *Store) ListDefinitions() []domain.Definition {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]domain.Definition, 0, len(s.defs))
	for _, d := range s.defs {
		out = append(out, d)
	}
	return out
}
func (s *Store) PutExecution(e *domain.Execution) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.execs[e.ID] = e
	if e.IdempotencyKey != "" {
		s.idem[e.IdempotencyKey] = e.ID
	}
}
func (s *Store) GetExecution(id string) (*domain.Execution, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.execs[id]
	return e, ok
}
func (s *Store) FindIdem(k string) (*domain.Execution, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	id, ok := s.idem[k]
	if !ok {
		return nil, false
	}
	e, ok := s.execs[id]
	return e, ok
}
func (s *Store) ListExecutions() []*domain.Execution {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*domain.Execution, 0, len(s.execs))
	for _, e := range s.execs {
		out = append(out, e)
	}
	return out
}
func (s *Store) AcquireLease(exec string, ttl time.Duration, now time.Time) Lease {
	s.mu.Lock()
	defer s.mu.Unlock()
	old := s.leases[exec]
	l := Lease{ID: exec + "-lease", ExecutionID: exec, ExpiresAt: now.Add(ttl), Fence: old.Fence + 1}
	s.leases[exec] = l
	if e := s.execs[exec]; e != nil {
		e.LeaseID = l.ID
		e.Fence = l.Fence
	}
	return l
}
func (s *Store) Lease(exec string) (Lease, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	l, ok := s.leases[exec]
	return l, ok
}
