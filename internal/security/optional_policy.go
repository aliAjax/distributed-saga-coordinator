package security

import (
	"errors"
	"reflect"
)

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
	value := reflect.ValueOf(policy)
	return value.Kind() != reflect.Pointer || !value.IsNil()
}

func RequirePolicy(policy DefinitionPolicy) error {
	if !PolicyAvailable(policy) {
		return errors.New("definition policy required")
	}
	if !policy.Allowed() {
		return errors.New("definition rejected by policy")
	}
	return nil
}
