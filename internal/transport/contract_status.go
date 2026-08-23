package transport

import (
	"errors"
	"example.com/saga-coordinator/internal/definition_validator"
	"net/http"
)

func contractValidationStatus(err error) int {
	if errors.Is(err, definition_validator.ErrContractIssue) {
		return http.StatusInternalServerError
	}
	return http.StatusInternalServerError
}
