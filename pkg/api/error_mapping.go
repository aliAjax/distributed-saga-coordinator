package api

import (
	"context"
	"example.com/saga-coordinator/internal/domain"
	"net/http"
)

func StatusForFailure(err error) int {
	switch err {
	case nil:
		return http.StatusOK
	case domain.ErrNotFound:
		return http.StatusNotFound
	case domain.ErrConflict:
		return http.StatusConflict
	case context.DeadlineExceeded, domain.ErrLeaseExpired:
		return http.StatusGatewayTimeout
	default:
		return http.StatusInternalServerError
	}
}

func ShouldRetryFailure(err error) bool {
	switch err {
	case context.DeadlineExceeded, domain.ErrLeaseExpired:
		return true
	default:
		return false
	}
}
