package observability

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type Span struct {
	TraceID  string
	SpanID   string
	Name     string
	Started  time.Time
	Finished time.Time
	Attrs    map[string]string
}

type Tracer struct {
	mu    sync.Mutex
	spans []Span
}

func NewTracer() *Tracer { return &Tracer{spans: []Span{}} }

func (t *Tracer) Start(_ context.Context, name string) (*Span, func()) {
	now := time.Now()
	s := &Span{TraceID: now.UTC().Format("20060102150405"), SpanID: fmt.Sprintf("%d", now.UnixNano()), Name: name, Started: now, Attrs: map[string]string{}}
	return s, func() { s.Finished = time.Now(); t.mu.Lock(); t.spans = append(t.spans, *s); t.mu.Unlock() }
}

func (t *Tracer) Spans() []Span {
	t.mu.Lock()
	defer t.mu.Unlock()
	return append([]Span(nil), t.spans...)
}

func (s *Span) Set(key, value string) {
	if s.Attrs == nil {
		s.Attrs = map[string]string{}
	}
	s.Attrs[key] = value
}
func (s Span) Duration() time.Duration { return s.Finished.Sub(s.Started) }

type EventCounter struct {
	mu     sync.Mutex
	values map[string]int64
}

func NewEventCounter() *EventCounter             { return &EventCounter{values: map[string]int64{}} }
func (c *EventCounter) Add(name string, n int64) { c.mu.Lock(); c.values[name] += n; c.mu.Unlock() }
func (c *EventCounter) Inc(name string)          { c.Add(name, 1) }
func (c *EventCounter) Get(name string) int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.values[name]
}
func (c *EventCounter) Snapshot() map[string]int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := map[string]int64{}
	for k, v := range c.values {
		out[k] = v
	}
	return out
}
