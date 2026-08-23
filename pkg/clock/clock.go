package clock

import (
	"sync"
	"time"
)

type Clock interface {
	Now() time.Time
	Sleep(time.Duration)
}
type Real struct{}

func (Real) Now() time.Time        { return time.Now() }
func (Real) Sleep(d time.Duration) { time.Sleep(d) }

type Manual struct {
	mu  sync.Mutex
	now time.Time
}

func NewManual(t time.Time) *Manual       { return &Manual{now: t} }
func (m *Manual) Now() time.Time          { m.mu.Lock(); defer m.mu.Unlock(); return m.now }
func (m *Manual) Sleep(d time.Duration)   { m.Advance(d) }
func (m *Manual) Advance(d time.Duration) { m.mu.Lock(); m.now = m.now.Add(d); m.mu.Unlock() }
