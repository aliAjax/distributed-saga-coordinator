package workers

import (
	"context"
	"example.com/saga-coordinator/internal/repository"
	"sync"
	"time"
)

type Reconciler struct {
	store    *repository.Store
	interval time.Duration
	cancel   context.CancelFunc
	wg       sync.WaitGroup
	runs     int
}

func NewReconciler(s *repository.Store, d time.Duration) *Reconciler {
	if d <= 0 {
		d = time.Second
	}
	return &Reconciler{store: s, interval: d}
}
func (r *Reconciler) Start(ctx context.Context) {
	ctx, c := context.WithCancel(ctx)
	r.cancel = c
	r.wg.Add(1)
	go func() {
		defer r.wg.Done()
		t := time.NewTicker(r.interval)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				r.runs++
			}
		}
	}()
}
func (r *Reconciler) Stop() {
	if r.cancel != nil {
		r.cancel()
	}
	r.wg.Wait()
}
func (r *Reconciler) Runs() int      { return r.runs }
func (r *Reconciler) StoreSize() int { return len(r.store.ListExecutions()) }
