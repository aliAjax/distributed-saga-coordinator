package domain

func ActiveStepViews(e *Execution) []StepExecution {
	return copyStepViews(e, func(x *StepExecution) bool { return x.Status == StepRunning })
}

func TerminalStepViews(e *Execution) []StepExecution {
	return copyStepViews(e, func(x *StepExecution) bool {
		return x.Status == StepSucceeded || x.Status == StepFailed || x.Status == StepCompensated
	})
}

func copyStepViews(e *Execution, keep func(*StepExecution) bool) []StepExecution {
	out := make([]StepExecution, 0, len(e.Steps))
	for _, step := range e.Steps {
		if keep(step) {
			copy := *step
			if step.Response != nil {
				copy.Response = cloneAnyMap(step.Response)
			}
			out = append(out, copy)
		}
	}
	return out
}

func cloneAnyMap(in map[string]any) map[string]any {
	out := make(map[string]any, len(in))
	for key, value := range in {
		out[key] = value
	}
	return out
}
