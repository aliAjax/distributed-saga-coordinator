package orchestrator

import (
	"context"
	"example.com/saga-coordinator/internal/domain"
	"fmt"
	"time"
)

type ReconcileResult struct {
	ExecutionID string                 `json:"execution_id"`
	Status      domain.ExecutionStatus `json:"status"`
	Recovered   bool                   `json:"recovered"`
	Message     string                 `json:"message"`
}

func (s *Service) Reconcile(ctx context.Context, eid string) ReconcileResult {
	e, ok := s.Store.GetExecution(eid)
	if !ok {
		return ReconcileResult{ExecutionID: eid, Message: "not found"}
	}
	d, _ := s.Store.GetDefinition(e.DefinitionID)
	l, lease := s.Store.Lease(eid)
	if lease && !l.Valid(time.Now()) {
		s.Store.AcquireLease(eid, time.Minute, time.Now())
		e.Mu.Lock()
		e.AppendEvent("lease.recovered", "", map[string]any{"fence": e.Fence}, time.Now())
		if e.Status == domain.Running || e.Status == domain.Waiting {
			e.Status = domain.Running
			e.Mu.Unlock()
			go s.run(ctx, e, d)
			return ReconcileResult{ExecutionID: eid, Status: e.Status, Recovered: true, Message: "lease recovered"}
		}
		e.Mu.Unlock()
	}
	return ReconcileResult{ExecutionID: eid, Status: e.Status, Message: fmt.Sprintf("no recovery needed; lease=%v", lease)}
}
func (_ *Service) Health() map[string]any {
	return map[string]any{"status": "ok", "component": "orchestrator"}
}
