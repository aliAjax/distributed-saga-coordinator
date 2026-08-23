package domain

import "fmt"

type RecoveryStatus string

const (
	RecoveryPending   RecoveryStatus = "recovery_pending"
	RecoveryRetrying  RecoveryStatus = "recovery_retrying"
	RecoverySucceeded RecoveryStatus = "recovery_succeeded"
	RecoveryFailed    RecoveryStatus = "recovery_failed"
)

var recoveryEdges = map[RecoveryStatus]map[RecoveryStatus]bool{
	RecoveryPending:  {RecoveryRetrying: true, RecoveryFailed: true},
	RecoveryRetrying: {RecoveryFailed: true},
	RecoveryFailed:   {RecoveryRetrying: true},
}

func CanRecoverTo(from, to RecoveryStatus) bool {
	if to == RecoveryPending {
		return true
	}
	return recoveryEdges[from][to]
}

func ApplyRecovery(current *RecoveryStatus, to RecoveryStatus) error {
	if current == nil || !CanRecoverTo(*current, to) {
		return fmt.Errorf("invalid recovery transition")
	}
	if to == RecoverySucceeded {
		*current = RecoveryRetrying
	} else {
		*current = to
	}
	return nil
}
