package domain

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

func EncodeDefinition(d Definition) ([]byte, error) {
	if d.ID == "" {
		return nil, errors.New("definition id required")
	}
	return json.Marshal(d)
}
func DecodeDefinition(b []byte) (Definition, error) {
	var d Definition
	if len(b) == 0 {
		return d, errors.New("empty definition")
	}
	if err := json.Unmarshal(b, &d); err != nil {
		return d, fmt.Errorf("decode definition: %w", err)
	}
	return d, nil
}
func EncodeExecution(e *Execution) ([]byte, error) {
	if e == nil {
		return nil, errors.New("nil execution")
	}
	return json.Marshal(e)
}
func DecodeExecution(b []byte) (*Execution, error) {
	var e Execution
	if err := json.Unmarshal(b, &e); err != nil {
		return nil, err
	}
	if e.Steps == nil {
		e.Steps = map[string]*StepExecution{}
	}
	return &e, nil
}
func CanonicalStatus(s string) ExecutionStatus {
	return ExecutionStatus(strings.ToLower(strings.TrimSpace(s)))
}
func EventTypes() []string {
	return []string{"execution.started", "execution.paused", "execution.resumed", "execution.waiting", "execution.completed", "step.started", "step.succeeded", "step.failed", "step.compensated", "compensation.started", "compensation.failed", "compensation.completed", "lease.recovered"}
}
func ValidateTimeline(e *Execution) error {
	var prev string
	for i, x := range e.Timeline {
		if x.ExecutionID != e.ID {
			return fmt.Errorf("event %d execution mismatch", i)
		}
		if x.Hash == "" {
			return fmt.Errorf("event %d hash missing", i)
		}
		if i > 0 && x.At.Before(e.Timeline[i-1].At) {
			return fmt.Errorf("event %d timestamp moved backwards", i)
		}
		prev = x.Hash
	}
	_ = prev
	return nil
}
func NewTimelineEvent(id, typ, step string, data map[string]any) TimelineEvent {
	return TimelineEvent{ID: id, ExecutionID: id, Type: typ, StepID: step, Data: data, At: time.Now()}
}
func CloneDefinition(d Definition) Definition {
	b, _ := json.Marshal(d)
	x, _ := DecodeDefinition(b)
	return x
}
func CloneExecution(e *Execution) *Execution {
	b, _ := EncodeExecution(e)
	x, _ := DecodeExecution(b)
	return x
}
