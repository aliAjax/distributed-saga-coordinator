package orchestrator

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"example.com/saga-coordinator/internal/compensation"
	"example.com/saga-coordinator/internal/definition_validator"
	"example.com/saga-coordinator/internal/domain"
	"example.com/saga-coordinator/internal/outbox_inbox"
	"example.com/saga-coordinator/internal/participant"
	"example.com/saga-coordinator/internal/repository"
	"fmt"
	"sync"
	"time"
)

type Service struct {
	Store        *repository.Store
	Participants participant.Adapter
	Bus          *outbox_inbox.Store
	mu           sync.Mutex
}

func New(s *repository.Store, p participant.Adapter, b *outbox_inbox.Store) *Service {
	return &Service{Store: s, Participants: p, Bus: b}
}
func (s *Service) Validate(id string) (definition_validator.Result, error) {
	d, ok := s.Store.GetDefinition(id)
	if !ok {
		return definition_validator.Result{}, domain.ErrNotFound
	}
	return definition_validator.Validate(d), nil
}
func (s *Service) Publish(id string) error {
	d, ok := s.Store.GetDefinition(id)
	if !ok {
		return domain.ErrNotFound
	}
	r := definition_validator.Validate(d)
	if !r.Valid {
		return domain.ErrInvalid
	}
	d.Status = domain.Published
	d.UpdatedAt = time.Now()
	d.ETag = d.ComputeETag()
	s.Store.PutDefinition(d)
	return nil
}
func (s *Service) Start(ctx context.Context, defID, key string) (*domain.Execution, error) {
	if e, ok := s.Store.FindIdem(key); ok {
		return e, nil
	}
	d, ok := s.Store.GetDefinition(defID)
	if !ok {
		return nil, domain.ErrNotFound
	}
	if d.Status != domain.Published {
		return nil, fmt.Errorf("definition is not published")
	}
	now := time.Now()
	e := &domain.Execution{ID: newID(), DefinitionID: defID, DefinitionVersion: d.Version, Status: domain.Running, IdempotencyKey: key, Attempt: 1, Steps: map[string]*domain.StepExecution{}, CreatedAt: now, UpdatedAt: now}
	for _, st := range d.Steps {
		e.Steps[st.ID] = &domain.StepExecution{StepID: st.ID, Status: domain.StepPending}
	}
	e.AppendEvent("execution.started", "", map[string]any{"definition": defID}, now)
	s.Store.PutExecution(e)
	s.Store.AcquireLease(e.ID, time.Minute, now)
	go s.run(context.Background(), e, d)
	return e, nil
}
func (s *Service) run(ctx context.Context, e *domain.Execution, d domain.Definition) {
	for {
		e.Mu.Lock()
		if e.Status != domain.Running {
			e.Mu.Unlock()
			return
		}
		ready := []domain.Step{}
		pending := 0
		for _, st := range d.Steps {
			x := e.Steps[st.ID]
			if x.Status == domain.StepPending {
				pending++
				if e.StepReady(st) {
					ready = append(ready, st)
				}
			}
		}
		if pending == 0 {
			e.Status = domain.Completed
			e.AppendEvent("execution.completed", "", nil, time.Now())
			e.Mu.Unlock()
			return
		}
		if len(ready) == 0 {
			e.Status = domain.Waiting
			e.AppendEvent("execution.waiting", "", map[string]any{"pending": pending}, time.Now())
			e.Mu.Unlock()
			return
		}
		for _, st := range ready {
			e.Steps[st.ID].Status = domain.StepRunning
			e.Steps[st.ID].StartedAt = ptr(time.Now())
			e.AppendEvent("step.started", st.ID, nil, time.Now())
		}
		e.Mu.Unlock()
		var wg sync.WaitGroup
		for _, st := range ready {
			st := st
			wg.Add(1)
			go func() { defer wg.Done(); s.executeStep(ctx, e, st) }()
		}
		wg.Wait()
	}
}
func (s *Service) executeStep(ctx context.Context, e *domain.Execution, st domain.Step) {
	x := e.Steps[st.ID]
	for n := 1; n <= st.Forward.MaxAttempts; n++ {
		x.Attempt = n
		c, cancel := context.WithTimeout(ctx, time.Duration(st.Forward.TimeoutSeconds)*time.Second)
		r, err := s.Participants.Execute(c, st.Forward, e.ID+":"+st.ID, e.Fence, n)
		cancel()
		if err == nil && r.Success {
			e.Mu.Lock()
			x.Status = domain.StepSucceeded
			x.Response = map[string]any{"message": r.Message, "duplicate": r.Duplicate}
			x.FinishedAt = ptr(time.Now())
			e.AppendEvent("step.succeeded", st.ID, x.Response, time.Now())
			e.Mu.Unlock()
			s.Bus.Enqueue(outbox_inbox.Message{ID: newID(), Kind: "step.succeeded", AggregateID: e.ID, Payload: x.Response, CreatedAt: time.Now()})
			return
		}
		x.Error = fmt.Sprint(err)
		if err == nil {
			x.Error = r.Message
		}
		time.Sleep(time.Duration(n*10) * time.Millisecond)
	}
	e.Mu.Lock()
	x.Status = domain.StepFailed

	e.Status = domain.Compensating
	e.LastError = x.Error
	e.AppendEvent("step.failed", st.ID, map[string]any{"error": x.Error}, time.Now())
	e.Mu.Unlock()
}
func (s *Service) Pause(eid string) error {
	e, ok := s.Store.GetExecution(eid)
	if !ok {
		return domain.ErrNotFound
	}
	e.Mu.Lock()
	defer e.Mu.Unlock()
	if e.IsTerminal() {
		return domain.ErrConflict
	}
	e.Status = domain.Paused
	e.AppendEvent("execution.paused", "", nil, time.Now())
	return nil
}
func (s *Service) Resume(ctx context.Context, eid string) error {
	e, ok := s.Store.GetExecution(eid)
	if !ok {
		return domain.ErrNotFound
	}
	d, _ := s.Store.GetDefinition(e.DefinitionID)
	e.Mu.Lock()
	if e.Status != domain.Paused && e.Status != domain.Waiting {
		return domain.ErrConflict
	}
	e.Status = domain.Running
	e.AppendEvent("execution.resumed", "", nil, time.Now())
	e.Mu.Unlock()
	go s.run(ctx, e, d)
	return nil
}
func (s *Service) Compensate(ctx context.Context, eid string) error {
	e, ok := s.Store.GetExecution(eid)
	if !ok {
		return domain.ErrNotFound
	}
	d, _ := s.Store.GetDefinition(e.DefinitionID)
	e.Mu.Lock()
	e.Status = domain.Compensating
	e.AppendEvent("compensation.started", "", nil, time.Now())
	e.Mu.Unlock()
	p := compensation.Build(e, d)
	for _, st := range p.Steps {
		a := st.Compensation
		if a == nil {
			continue
		}
		c, cancel := context.WithTimeout(ctx, time.Duration(a.TimeoutSeconds)*time.Second)
		r, err := s.Participants.Compensate(c, *a, e.ID+":"+st.ID, e.Fence, 1)
		cancel()
		e.Mu.Lock()
		if err != nil || !r.Success {
			e.Status = domain.ManualReview
			e.AppendEvent("compensation.failed", st.ID, map[string]any{"error": fmt.Sprint(err)}, time.Now())
			e.Mu.Unlock()
			return err
		}
		e.Steps[st.ID].Status = domain.StepCompensated
		e.AppendEvent("step.compensated", st.ID, nil, time.Now())
		e.Mu.Unlock()
	}
	e.Mu.Lock()
	e.Status = domain.Failed
	e.AppendEvent("compensation.completed", "", nil, time.Now())
	e.Mu.Unlock()
	return nil
}
func ptr(t time.Time) *time.Time { return &t }
func newID() string              { b := make([]byte, 12); _, _ = rand.Read(b); return "ex-" + hex.EncodeToString(b) }
