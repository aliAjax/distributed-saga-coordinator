package security

import (
	"errors"
	"example.com/saga-coordinator/internal/domain"
	"strings"
)

type Policy struct {
	AllowedParticipants map[string]bool
	MaxSteps            int
	RequireCompensation bool
	AllowChoreography   bool
}

func DefaultPolicy() Policy {
	return Policy{AllowedParticipants: map[string]bool{}, MaxSteps: 100, RequireCompensation: true, AllowChoreography: true}
}
func (p Policy) Check(d domain.Definition) error {
	if p.MaxSteps > 0 && len(d.Steps) > p.MaxSteps {
		return errors.New("step count exceeds policy")
	}
	if d.Mode == domain.Choreography && !p.AllowChoreography {
		return errors.New("choreography disabled")
	}
	for _, s := range d.Steps {
		if p.RequireCompensation && s.Compensation == nil {
			return errors.New("compensation required")
		}
		if len(p.AllowedParticipants) > 0 && !p.AllowedParticipants[s.Forward.Participant] {
			return errors.New("participant not allowed: " + s.Forward.Participant)
		}
	}
	return nil
}
func SanitizePayload(m map[string]any, secretKeys ...string) map[string]any {
	out := map[string]any{}
	for k, v := range m {
		out[k] = v
	}
	for _, k := range secretKeys {
		if _, ok := out[k]; ok {
			out[k] = "[REDACTED]"
		}
	}
	return out
}
func NormalizeActor(v string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return "system"
	}
	return v
}
