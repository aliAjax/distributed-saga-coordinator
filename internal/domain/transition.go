package domain

import (
	"fmt"
	"time"
)

type Transition struct {
	From  ExecutionStatus
	Event string
	To    ExecutionStatus
}

var transitions = []Transition{{Running, "pause", Paused}, {Paused, "resume", Running}, {Running, "waiting", Waiting}, {Waiting, "resume", Running}, {Running, "complete", Completed}, {Running, "fail", Compensating}, {Compensating, "compensated", Failed}, {Compensating, "escalate", ManualReview}, {Running, "abort", Aborted}}

func CanTransition(from, to ExecutionStatus) bool {
	for _, t := range transitions {
		if t.From == from && t.To == to {
			return true
		}
	}
	return false
}
func ApplyTransition(e *Execution, to ExecutionStatus, event string) error {
	if !CanTransition(e.Status, to) {
		return fmt.Errorf("invalid transition %s -> %s", e.Status, to)
	}
	e.Status = to
	e.AppendEvent(event, "", nil, time.Now())
	return nil
}
func TransitionTable() []Transition { return append([]Transition(nil), transitions...) }
func IsAllowedCommand(status ExecutionStatus, command string) bool {
	switch command {
	case "pause":
		return status == Running || status == Waiting
	case "resume":
		return status == Paused || status == Waiting
	case "abort":
		return status == Running || status == Waiting || status == Paused
	case "compensate":
		return status == Compensating || status == Failed
	default:
		return false
	}
}
func StatusDescription(s ExecutionStatus) string {
	m := map[ExecutionStatus]string{Running: "forward actions are executing", Waiting: "waiting for dependencies or callback", Compensating: "reverse actions are executing", Completed: "all required steps succeeded", Failed: "forward action failed and compensation finished", ManualReview: "operator intervention required", Aborted: "safely terminated", Paused: "operator paused execution"}
	return m[s]
}
