package orchestrator

import "example.com/saga-coordinator/internal/domain"

func ActiveRecoveryStates(s domain.RecoveryStatus) bool {
	return s == domain.RecoveryPending || s == domain.RecoveryRetrying
}

func PublicRecoveryStatus(s domain.RecoveryStatus) string {
	switch s {
	case domain.RecoveryPending:
		return "pending"
	case domain.RecoveryRetrying:
		return "retrying"
	case domain.RecoverySucceeded:
		return "succeeded"
	case domain.RecoveryFailed:
		return "failed"
	default:
		return "unknown"
	}
}
