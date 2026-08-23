package domain

import (
	"sort"
	"time"
)

type ExecutionFilter struct {
	Status       ExecutionStatus
	DefinitionID string
	From, To     time.Time
	Limit        int
	Cursor       string
}

func FilterExecutions(xs []*Execution, f ExecutionFilter) []*Execution {
	out := []*Execution{}
	for _, e := range xs {
		if f.Status != "" && e.Status != f.Status {
			continue
		}
		if f.DefinitionID != "" && e.DefinitionID != f.DefinitionID {
			continue
		}
		if !f.From.IsZero() && e.CreatedAt.Before(f.From) {
			continue
		}
		if !f.To.IsZero() && e.CreatedAt.After(f.To) {
			continue
		}
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	if f.Limit > 0 && len(out) > f.Limit {
		return out[:f.Limit]
	}
	return out
}
func TimelineSince(e *Execution, after string) []TimelineEvent {
	if after == "" {
		return append([]TimelineEvent(nil), e.Timeline...)
	}
	for i, x := range e.Timeline {
		if x.ID == after {
			return append([]TimelineEvent(nil), e.Timeline[i+1:]...)
		}
	}
	return nil
}
func LastEvent(e *Execution) (TimelineEvent, bool) {
	if len(e.Timeline) == 0 {
		return TimelineEvent{}, false
	}
	return e.Timeline[len(e.Timeline)-1], true
}
func StepCounts(e *Execution) map[StepStatus]int {
	m := map[StepStatus]int{}
	for _, x := range e.Steps {
		m[x.Status]++
	}
	return m
}
func Duration(e *Execution) time.Duration {
	if e.CreatedAt.IsZero() {
		return 0
	}
	return e.UpdatedAt.Sub(e.CreatedAt)
}
