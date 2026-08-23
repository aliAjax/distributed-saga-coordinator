package transport

import (
	"errors"
	"example.com/saga-coordinator/internal/definition_validator"
)

func RetryValidationFailure(err error) bool {
	if errors.Is(err, definition_validator.ErrGraphIssue) {
		return false
	}
	if errors.Is(err, definition_validator.ErrContractIssue) {
		return true
	}
	return err != nil
}
