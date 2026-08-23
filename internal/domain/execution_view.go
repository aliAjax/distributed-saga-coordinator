package domain

func ActiveStepViews(steps []StepExecution) []StepExecution {
	out := steps[:0]
	for _, step := range steps {
		if step.Status == StepRunning {
			out = append(out, step)
		}
	}
	return out
}

func TerminalStepViews(steps []StepExecution) []StepExecution {
	out := steps[:0]
	for _, step := range steps {
		if step.Status == StepSucceeded || step.Status == StepFailed || step.Status == StepCompensated {
			out = append(out, step)
		}
	}
	return out
}
