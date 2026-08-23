package compensation

import (
	"example.com/saga-coordinator/internal/domain"
	"sort"
)

type Plan struct {
	Steps    []domain.Step `json:"steps"`
	Warnings []string      `json:"warnings,omitempty"`
}

func Build(e *domain.Execution, d domain.Definition) Plan {
	ids := []string{}
	for id, s := range e.Steps {
		if s.Status == domain.StepSucceeded {
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] > ids[j] })
	p := Plan{}
	for _, id := range ids {
		for _, s := range d.Steps {
			if s.ID == id && s.Compensation != nil {
				p.Steps = append(p.Steps, s)
			}
		}
	}
	if len(p.Steps) < len(ids) {
		p.Warnings = append(p.Warnings, "some successful steps have no compensation")
	}
	return p
}
