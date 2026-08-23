package definition_validator

import (
	"example.com/saga-coordinator/internal/domain"
	"fmt"
	"strings"
)

type Issue struct {
	Path    string `json:"path"`
	Message string `json:"message"`
}
type Result struct {
	Valid  bool    `json:"valid"`
	Issues []Issue `json:"issues"`
}

func Validate(d domain.Definition) Result {
	r := Result{Valid: true}
	seen := map[string]bool{}
	for i, s := range d.Steps {
		p := fmt.Sprintf("steps[%d]", i)
		if s.ID == "" {
			r.Issues = append(r.Issues, Issue{p + ".id", "step id is required"})
		}
		if seen[s.ID] {
			r.Issues = append(r.Issues, Issue{p + ".id", "duplicate step id"})
		}
		seen[s.ID] = true
		if s.Forward.Participant == "" {
			r.Issues = append(r.Issues, Issue{p + ".forward.participant", "participant is required"})
		}
		if s.Forward.TimeoutSeconds <= 0 {
			r.Issues = append(r.Issues, Issue{p + ".forward.timeout_seconds", "timeout must be positive"})
		}
		if s.Forward.MaxAttempts <= 0 {
			r.Issues = append(r.Issues, Issue{p + ".forward.max_attempts", "max attempts must be positive"})
		}
		if s.Compensation == nil {
			r.Issues = append(r.Issues, Issue{p + ".compensation", "compensation is required"})
		}
		for _, dep := range s.DependsOn {
			if dep == s.ID {
				r.Issues = append(r.Issues, Issue{p + ".depends_on", "self dependency"})
			}
			if dep != "" && !containsID(d.Steps, dep) {
				r.Issues = append(r.Issues, Issue{p + ".depends_on", "unknown dependency: " + dep})
			}
		}
	}
	if len(d.Steps) == 0 {
		r.Issues = append(r.Issues, Issue{"steps", "at least one step required"})
	}
	if d.TimeoutSeconds <= 0 {
		r.Issues = append(r.Issues, Issue{"timeout_seconds", "definition timeout must be positive"})
	}
	if hasCycle(d) {
		r.Issues = append(r.Issues, Issue{"steps", "dependency graph contains cycle"})
	}
	r.Valid = len(r.Issues) == 0
	return r
}
func containsID(xs []domain.Step, id string) bool {
	for _, x := range xs {
		if x.ID == id {
			return true
		}
	}
	return false
}
func hasCycle(d domain.Definition) bool {
	state := map[string]int{}
	var visit func(string) bool
	visit = func(id string) bool {
		if state[id] == 1 {
			return true
		}
		if state[id] == 2 {
			return false
		}
		state[id] = 1
		for _, s := range d.Steps {
			if s.ID == id {
				for _, dep := range s.DependsOn {
					if visit(dep) {
						return true
					}
				}
			}
		}
		state[id] = 2
		return false
	}
	for _, s := range d.Steps {
		if visit(s.ID) {
			return true
		}
	}
	return false
}
func Normalize(d *domain.Definition) {
	d.Name = strings.TrimSpace(d.Name)
	if d.Mode == "" {
		d.Mode = domain.Orchestration
	}
	if d.Version == 0 {
		d.Version = 1
	}
	d.ETag = d.ComputeETag()
}
