package compensation

import (
	"example.com/saga-coordinator/internal/domain"
	"sort"
)

type Recovery struct {
	ExecutionID string
	Compensated []string
	Remaining   []string
	Manual      bool
}

func Recover(e *domain.Execution, d domain.Definition) Recovery {
	r := Recovery{ExecutionID: e.ID}
	ids := []string{}
	for _, s := range d.Steps {
		if x := e.Steps[s.ID]; x != nil && x.Status == domain.StepSucceeded {
			ids = append(ids, s.ID)
			if x.Status == domain.StepCompensated {
				r.Compensated = append(r.Compensated, s.ID)
			}
		}
	}
	sort.Sort(sort.Reverse(sort.StringSlice(ids)))
	for _, id := range ids {
		found := false
		for _, x := range r.Compensated {
			if x == id {
				found = true
			}
		}
		if !found {
			r.Remaining = append(r.Remaining, id)
		}
	}
	r.Manual = e.Status == domain.ManualReview
	return r
}
func Eligible(e *domain.Execution) bool {
	return e.Status == domain.Compensating || e.Status == domain.Failed || e.Status == domain.ManualReview
}
