package domain

import "strings"

func EvaluateCondition(expression string, values map[string]string) bool {
	expression = strings.TrimSpace(expression)
	if expression == "" {
		return true
	}
	parts := strings.SplitN(expression, "=", 2)
	if len(parts) != 2 {
		return false
	}
	return values[strings.TrimSpace(parts[0])] == strings.TrimSpace(parts[1])
}
func DependenciesReady(step Step, completed map[string]bool) bool {
	for _, dep := range step.DependsOn {
		if !completed[dep] {
			return false
		}
	}
	return true
}
