package participant

import (
	"context"
	"errors"
	"example.com/saga-coordinator/internal/domain"
	"math/rand"
	"sync"
	"time"
)

type Receipt struct {
	Success   bool   `json:"success"`
	Duplicate bool   `json:"duplicate"`
	Message   string `json:"message"`
	Attempt   int    `json:"attempt"`
	Fencing   uint64 `json:"fencing"`
}
type Adapter interface {
	Execute(context.Context, domain.Action, string, uint64, int) (Receipt, error)
	Compensate(context.Context, domain.Action, string, uint64, int) (Receipt, error)
}
type Simulator struct {
	mu     sync.Mutex
	calls  map[string]int
	Fail   map[string]bool
	Delay  map[string]time.Duration
	Random bool
}

func NewSimulator() *Simulator {
	return &Simulator{calls: map[string]int{}, Fail: map[string]bool{}, Delay: map[string]time.Duration{}}
}
func (s *Simulator) run(ctx context.Context, a domain.Action, key string, fence uint64, attempt int) (Receipt, error) {
	s.mu.Lock()
	s.calls[key]++
	n := s.calls[key]
	s.mu.Unlock()
	if d := s.Delay[a.Name]; d > 0 {
		t := time.NewTimer(d)
		select {
		case <-ctx.Done():
			t.Stop()
			return Receipt{}, ctx.Err()
		case <-t.C:
		}
	}
	if s.Fail[a.Name] {
		return Receipt{Success: false, Attempt: attempt, Fencing: fence, Message: "simulated participant failure"}, nil
	}
	if n > 1 {
		return Receipt{Success: true, Duplicate: true, Attempt: attempt, Fencing: fence, Message: "idempotent duplicate"}, nil
	}
	if s.Random && rand.Intn(10) == 0 {
		return Receipt{}, errors.New("transient participant transport error")
	}
	return Receipt{Success: true, Attempt: attempt, Fencing: fence, Message: "accepted"}, nil
}
func (s *Simulator) Execute(ctx context.Context, a domain.Action, k string, f uint64, n int) (Receipt, error) {
	return s.run(ctx, a, k, f, n)
}
func (s *Simulator) Compensate(ctx context.Context, a domain.Action, k string, f uint64, n int) (Receipt, error) {
	return s.run(ctx, a, k+":comp", f, n)
}
