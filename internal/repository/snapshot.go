package repository

import (
	"encoding/json"
	"example.com/saga-coordinator/internal/domain"
	"sync"
	"time"
)

type Snapshot struct {
	At          time.Time
	Definitions []domain.Definition
	Executions  []*domain.Execution
}

func (s *Store) Snapshot() Snapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	d := make([]domain.Definition, 0, len(s.defs))
	for _, x := range s.defs {
		d = append(d, x)
	}
	e := make([]*domain.Execution, 0, len(s.execs))
	for _, x := range s.execs {
		e = append(e, x)
	}
	return Snapshot{At: time.Now(), Definitions: d, Executions: e}
}
func EncodeSnapshot(x Snapshot) ([]byte, error) { return json.Marshal(x) }
func DecodeSnapshot(b []byte) (Snapshot, error) {
	var x Snapshot
	err := json.Unmarshal(b, &x)
	return x, err
}
func (s *Store) Restore(x Snapshot) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.defs = map[string]domain.Definition{}
	s.execs = map[string]*domain.Execution{}
	s.idem = map[string]string{}
	for _, d := range x.Definitions {
		s.defs[d.ID] = d
	}
	for _, e := range x.Executions {
		s.execs[e.ID] = e
		if e.IdempotencyKey != "" {
			s.idem[e.IdempotencyKey] = e.ID
		}
	}
}
func MergeSnapshots(a, b Snapshot) Snapshot {
	out := a
	if b.At.After(a.At) {
		out = b
	}
	return out
}

var _ sync.Locker
