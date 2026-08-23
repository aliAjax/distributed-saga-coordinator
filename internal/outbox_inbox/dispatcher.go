package outbox_inbox

import (
	"context"
	"sync"
	"time"
)

type Handler func(context.Context, Message) error
type Dispatcher struct {
	store    *Store
	mu       sync.Mutex
	handlers map[string]Handler
	stop     chan struct{}
	done     chan struct{}
	interval time.Duration
}

func NewDispatcher(s *Store, d time.Duration) *Dispatcher {
	if d <= 0 {
		d = time.Second
	}
	return &Dispatcher{store: s, handlers: map[string]Handler{}, stop: make(chan struct{}), done: make(chan struct{}), interval: d}
}
func (d *Dispatcher) Register(kind string, h Handler) {
	d.mu.Lock()
	d.handlers[kind] = h
	d.mu.Unlock()
}
func (d *Dispatcher) Start(ctx context.Context) {
	go func() {
		defer close(d.done)
		t := time.NewTicker(d.interval)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-d.stop:
				return
			case <-t.C:
				d.Dispatch(ctx)
			}
		}
	}()
}
func (d *Dispatcher) Stop() { close(d.stop); <-d.done }
func (d *Dispatcher) Dispatch(ctx context.Context) {
	for _, m := range d.store.Pending() {
		d.mu.Lock()
		h := d.handlers[m.Kind]
		d.mu.Unlock()
		if h == nil {
			continue
		}
		if err := h(ctx, m); err == nil {
			d.store.MarkDelivered(m.ID)
		}
	}
}
func (d *Dispatcher) Pending() int { return len(d.store.Pending()) }
