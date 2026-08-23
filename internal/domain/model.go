package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

type DefinitionStatus string

const (
	Draft     DefinitionStatus = "draft"
	Validated DefinitionStatus = "validated"
	Published DefinitionStatus = "published"
)

type ExecutionStatus string

const (
	Running      ExecutionStatus = "running"
	Waiting      ExecutionStatus = "waiting"
	Compensating ExecutionStatus = "compensating"
	Completed    ExecutionStatus = "completed"
	Failed       ExecutionStatus = "failed"
	ManualReview ExecutionStatus = "manual_review"
	Aborted      ExecutionStatus = "aborted"
	Paused       ExecutionStatus = "paused"
)

type StepStatus string

const (
	StepPending     StepStatus = "pending"
	StepRunning     StepStatus = "running"
	StepSucceeded   StepStatus = "succeeded"
	StepFailed      StepStatus = "failed"
	StepCompensated StepStatus = "compensated"
	StepSkipped     StepStatus = "skipped"
)

type Mode string

const (
	Orchestration Mode = "orchestration"
	Choreography  Mode = "choreography"
)

type Action struct {
	Name           string         `json:"name"`
	Participant    string         `json:"participant"`
	TimeoutSeconds int            `json:"timeout_seconds"`
	MaxAttempts    int            `json:"max_attempts"`
	Payload        map[string]any `json:"payload,omitempty"`
}
type Step struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	DependsOn     []string `json:"depends_on,omitempty"`
	Forward       Action   `json:"forward"`
	Compensation  *Action  `json:"compensation,omitempty"`
	Condition     string   `json:"condition,omitempty"`
	ParallelGroup string   `json:"parallel_group,omitempty"`
	Required      bool     `json:"required"`
}
type Definition struct {
	ID             string           `json:"id"`
	Name           string           `json:"name"`
	Version        int              `json:"version"`
	Mode           Mode             `json:"mode"`
	Status         DefinitionStatus `json:"status"`
	Steps          []Step           `json:"steps"`
	TimeoutSeconds int              `json:"timeout_seconds"`
	CreatedAt      time.Time        `json:"created_at"`
	UpdatedAt      time.Time        `json:"updated_at"`
	ETag           string           `json:"etag"`
}
type StepExecution struct {
	StepID     string         `json:"step_id"`
	Status     StepStatus     `json:"status"`
	Attempt    int            `json:"attempt"`
	StartedAt  *time.Time     `json:"started_at,omitempty"`
	FinishedAt *time.Time     `json:"finished_at,omitempty"`
	Error      string         `json:"error,omitempty"`
	Response   map[string]any `json:"response,omitempty"`
	LeaseID    string         `json:"lease_id,omitempty"`
	Fence      uint64         `json:"fence"`
}
type TimelineEvent struct {
	ID          string         `json:"id"`
	ExecutionID string         `json:"execution_id"`
	Type        string         `json:"type"`
	StepID      string         `json:"step_id,omitempty"`
	Data        map[string]any `json:"data,omitempty"`
	At          time.Time      `json:"at"`
	Hash        string         `json:"hash"`
}
type Execution struct {
	ID                string                    `json:"id"`
	DefinitionID      string                    `json:"definition_id"`
	DefinitionVersion int                       `json:"definition_version"`
	Status            ExecutionStatus           `json:"status"`
	IdempotencyKey    string                    `json:"idempotency_key"`
	Attempt           int                       `json:"attempt"`
	Fence             uint64                    `json:"fence"`
	LeaseID           string                    `json:"lease_id"`
	Steps             map[string]*StepExecution `json:"steps"`
	Timeline          []TimelineEvent           `json:"timeline"`
	CreatedAt         time.Time                 `json:"created_at"`
	UpdatedAt         time.Time                 `json:"updated_at"`
	LastError         string                    `json:"last_error,omitempty"`
	Mu                sync.Mutex
}

var (
	ErrNotFound     = errors.New("not found")
	ErrConflict     = errors.New("conflict")
	ErrInvalid      = errors.New("invalid definition")
	ErrFenced       = errors.New("fenced execution")
	ErrLeaseExpired = errors.New("lease expired")
)

func (d Definition) ComputeETag() string {
	h := sha256.New()
	fmt.Fprintf(h, "%s:%d:%s", d.ID, d.Version, d.Name)
	ids := make([]string, len(d.Steps))
	for i, s := range d.Steps {
		ids[i] = fmt.Sprintf("%s:%v", s.ID, s.DependsOn)
	}
	sort.Strings(ids)
	for _, v := range ids {
		h.Write([]byte(v))
	}
	return hex.EncodeToString(h.Sum(nil))[:16]
}
func (e *Execution) AppendEvent(typ, step string, data map[string]any, now time.Time) TimelineEvent {
	prev := ""
	if len(e.Timeline) > 0 {
		prev = e.Timeline[len(e.Timeline)-1].Hash
	}
	raw := fmt.Sprintf("%s|%s|%s|%s", e.ID, typ, step, prev)
	h := sha256.Sum256([]byte(raw))
	ev := TimelineEvent{ID: fmt.Sprintf("ev-%d", len(e.Timeline)+1), ExecutionID: e.ID, Type: typ, StepID: step, Data: data, At: now, Hash: hex.EncodeToString(h[:])}
	e.Timeline = append(e.Timeline, ev)
	e.UpdatedAt = now
	return ev
}
func (e *Execution) IsTerminal() bool {
	return e.Status == Completed || e.Status == Failed || e.Status == Aborted || e.Status == ManualReview
}
func (e *Execution) StepReady(s Step) bool {
	for _, id := range s.DependsOn {
		x := e.Steps[id]
		if x == nil || x.Status != StepSucceeded {
			return false
		}
	}
	if strings.TrimSpace(s.Condition) == "false" {
		return false
	}
	return true
}
