package transport

import (
	"example.com/saga-coordinator/internal/domain"
	"net/http"
	"strings"
)

func method(r *http.Request, w http.ResponseWriter, allowed ...string) bool {
	for _, v := range allowed {
		if r.Method == v {
			return true
		}
	}
	w.Header().Set("Allow", strings.Join(allowed, ","))
	writeErr(w, http.StatusMethodNotAllowed, "method_not_allowed")
	return false
}
func header(r *http.Request, name string) string { return strings.TrimSpace(r.Header.Get(name)) }
func idempotency(r *http.Request) string {
	if v := header(r, "Idempotency-Key"); v != "" {
		return v
	}
	return header(r, "X-Idempotency-Key")
}
func etagMatch(r *http.Request, d domain.Definition) bool {
	v := header(r, "If-Match")
	return v == "" || v == d.ETag
}
func jsonContent(r *http.Request) bool {
	return strings.HasPrefix(r.Header.Get("Content-Type"), "application/json")
}
func requestID(r *http.Request) string {
	if v := header(r, "X-Request-ID"); v != "" {
		return v
	}
	return "generated"
}
