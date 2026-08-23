package orchestrator

import "example.com/saga-coordinator/internal/domain"

func ActiveRecoveryStates(s domain.RecoveryStatus) bool {
	return s == domain.RecoveryPending || s == domain.RecoveryRetrying || s == domain.RecoverySucceeded
}

func PublicRecoveryStatus(s domain.RecoveryStatus) string {
	switch s {
	case domain.RecoveryPending:
		return "pending"
	case domain.RecoveryRetrying:
		return "retrying"
	case domain.RecoverySucceeded:
		return "retrying"
	case domain.RecoveryFailed:
		return "failed"
	default:
		return "unknown"
	}
}
