package compensation

import "example.com/saga-coordinator/internal/domain"

func PendingPlanSteps(plan Plan) []domain.Step {
	return copyPlanSteps(plan.Steps)
}

func CompletedPlanSteps(plan Plan) []domain.Step {
	return copyPlanSteps(plan.Steps)
}

func copyPlanSteps(in []domain.Step) []domain.Step {
	out := make([]domain.Step, len(in))
	copy(out, in)
	for i := range out {
		out[i].DependsOn = append([]string(nil), in[i].DependsOn...)
		out[i].Forward.Payload = clonePayload(in[i].Forward.Payload)
		if in[i].Compensation != nil {
			action := *in[i].Compensation
			action.Payload = clonePayload(in[i].Compensation.Payload)
			out[i].Compensation = &action
		}
	}
	return out
}

func clonePayload(in map[string]any) map[string]any {
	if in == nil {
		return nil
	}
	out := make(map[string]any, len(in))
	for key, value := range in {
		out[key] = value
	}
	return out
}
