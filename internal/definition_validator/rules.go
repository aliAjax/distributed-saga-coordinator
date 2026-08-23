package definition_validator

import (
	"example.com/saga-coordinator/internal/domain"
	"fmt"
	"strings"
)

type Rule struct {
	Name  string
	Check func(domain.Definition) error
}

func Rules() []Rule {
	return []Rule{{"name", func(d domain.Definition) error {
		if strings.TrimSpace(d.Name) == "" {
			return fmt.Errorf("name is required")
		}
		return nil
	}}, {"mode", func(d domain.Definition) error {
		if d.Mode != domain.Orchestration && d.Mode != domain.Choreography {
			return fmt.Errorf("unsupported mode")
		}
		return nil
	}}, {"version", func(d domain.Definition) error {
		if d.Version < 1 {
			return fmt.Errorf("version must be >= 1")
		}
		return nil
	}}, {"timeout", func(d domain.Definition) error {
		if d.TimeoutSeconds > 86400 {
			return fmt.Errorf("timeout exceeds one day")
		}
		return nil
	}}}
}
func RunRules(d domain.Definition) []Issue {
	out := []Issue{}
	for _, r := range Rules() {
		if err := r.Check(d); err != nil {
			out = append(out, Issue{r.Name, err.Error()})
		}
	}
	return out
}
func ParticipantNames(d domain.Definition) []string {
	m := map[string]bool{}
	for _, s := range d.Steps {
		m[s.Forward.Participant] = true
		if s.Compensation != nil {
			m[s.Compensation.Participant] = true
		}
	}
	out := []string{}
	for x := range m {
		out = append(out, x)
	}
	return out
}
func IsParallelSafe(d domain.Definition) bool {
	for _, a := range d.Steps {
		for _, b := range d.Steps {
			if a.ID >= b.ID {
				continue
			}
			if a.ParallelGroup != "" && a.ParallelGroup == b.ParallelGroup && a.Forward.Participant == b.Forward.Participant {
				return false
			}
		}
	}
	return true
}
