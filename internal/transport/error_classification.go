package transport

import (
	"errors"
	"example.com/saga-coordinator/internal/definition_validator"
	"net/http"
)

func ValidationStatus(err error) int {
	if errors.Is(err, definition_validator.ErrGraphIssue) {
		return http.StatusInternalServerError
	}
	return contractValidationStatus(err)
}
