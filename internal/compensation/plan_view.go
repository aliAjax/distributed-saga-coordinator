package compensation

import "example.com/saga-coordinator/internal/domain"

func PendingPlanSteps(steps []domain.Step) []domain.Step {
	out := steps[:0]
	for _, step := range steps {
		if step.Required {
			out = append(out, step)
		}
	}
	return out
}

func CompletedPlanSteps(steps []domain.Step) []domain.Step {
	out := steps[:0]
	for _, step := range steps {
		if !step.Required {
			out = append(out, step)
		}
	}
	return out
}
