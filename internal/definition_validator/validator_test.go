package definition_validator

import (
	"example.com/saga-coordinator/internal/domain"
	"testing"
)

func TestValidateRejectsCycle(t *testing.T) {
	d := domain.Definition{ID: "d", Name: "cycle", Version: 1, TimeoutSeconds: 10, Steps: []domain.Step{{ID: "a", DependsOn: []string{"b"}, Forward: domain.Action{Participant: "p", TimeoutSeconds: 1, MaxAttempts: 1}, Compensation: &domain.Action{Participant: "p"}}, {ID: "b", DependsOn: []string{"a"}, Forward: domain.Action{Participant: "p", TimeoutSeconds: 1, MaxAttempts: 1}, Compensation: &domain.Action{Participant: "p"}}}}
	if Validate(d).Valid {
		t.Fatal("cycle accepted")
	}
}
func TestValidateValidDefinition(t *testing.T) {
	d := domain.Definition{ID: "d", Name: "valid", Version: 1, TimeoutSeconds: 10, Steps: []domain.Step{{ID: "a", Forward: domain.Action{Participant: "p", TimeoutSeconds: 1, MaxAttempts: 1}, Compensation: &domain.Action{Participant: "p"}}}}
	if !Validate(d).Valid {
		t.Fatal(Validate(d))
	}
}
