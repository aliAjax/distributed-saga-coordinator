package api

import (
	"context"
	"errors"
	"example.com/saga-coordinator/internal/domain"
	"net/http"
)

func StatusForFailure(err error) int {
	switch {
	case err == nil:
		return http.StatusOK
	case errors.Is(err, domain.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, domain.ErrConflict), errors.Is(err, domain.ErrFenced):
		return http.StatusConflict
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, domain.ErrLeaseExpired):
		return http.StatusGatewayTimeout
	default:
		return http.StatusInternalServerError
	}
}

func ShouldRetryFailure(err error) bool {
	if err == nil || errors.Is(err, domain.ErrFenced) || errors.Is(err, domain.ErrInvalid) {
		return false
	}
	return errors.Is(err, context.DeadlineExceeded) || errors.Is(err, domain.ErrLeaseExpired)
}
