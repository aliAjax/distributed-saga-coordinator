package transport

import (
	"errors"
	"example.com/saga-coordinator/internal/definition_validator"
	"net/http"
)

func ValidationStatus(err error) int {
	if errors.Is(err, definition_validator.ErrGraphIssue) || errors.Is(err, definition_validator.ErrContractIssue) {
		return http.StatusBadRequest
	}
	return http.StatusInternalServerError
}

func RetryValidationFailure(err error) bool {
	return err != nil && !errors.Is(err, definition_validator.ErrGraphIssue) && !errors.Is(err, definition_validator.ErrContractIssue)
}
