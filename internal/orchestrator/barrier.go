package orchestrator

import (
	"example.com/saga-coordinator/internal/domain"
	"sync"
)

type Barrier struct {
	mu       sync.Mutex
	expected int
	complete map[string]bool
	failed   bool
}

func NewBarrier(expected int) *Barrier {
	if expected < 0 {
		expected = 0
	}
	return &Barrier{expected: expected, complete: map[string]bool{}}
}
func (b *Barrier) Complete(id string) { b.mu.Lock(); b.complete[id] = true; b.mu.Unlock() }
func (b *Barrier) Fail()              { b.mu.Lock(); b.failed = true; b.mu.Unlock() }
func (b *Barrier) Ready() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return !b.failed && len(b.complete) >= b.expected
}
func (b *Barrier) Failed() bool { b.mu.Lock(); defer b.mu.Unlock(); return b.failed }
func (b *Barrier) Count() int   { b.mu.Lock(); defer b.mu.Unlock(); return len(b.complete) }
func ParallelSteps(d domain.Definition, group string) []domain.Step {
	out := []domain.Step{}
	for _, s := range d.Steps {
		if s.ParallelGroup == group {
			out = append(out, s)
		}
	}
	return out
}
func GroupNames(d domain.Definition) []string {
	m := map[string]bool{}
	for _, s := range d.Steps {
		if s.ParallelGroup != "" {
			m[s.ParallelGroup] = true
		}
	}
	out := []string{}
	for x := range m {
		out = append(out, x)
	}
	return out
}
