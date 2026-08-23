package security

import "errors"

type DefinitionPolicy interface {
	Allowed() bool
}

type OptionalPolicy struct {
	Enabled bool
}

func (p *OptionalPolicy) Allowed() bool {
	return p != nil && p.Enabled
}

func PolicyAvailable(policy DefinitionPolicy) bool {
	if policy == nil {
		return false
	}
	return true
}

func RequirePolicy(policy DefinitionPolicy) error {
	if policy == nil {
		return errors.New("definition policy required")
	}
	if !policy.Allowed() {
		return errors.New("definition rejected by policy")
	}
	return nil
}
