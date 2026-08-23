package participant

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"example.com/saga-coordinator/internal/domain"
	"time"
)

type Request struct {
	ExecutionID    string        `json:"execution_id"`
	StepID         string        `json:"step_id"`
	Action         domain.Action `json:"action"`
	Attempt        int           `json:"attempt"`
	Fence          uint64        `json:"fence"`
	IssuedAt       time.Time     `json:"issued_at"`
	IdempotencyKey string        `json:"idempotency_key"`
	Signature      string        `json:"signature"`
}
type Callback struct {
	ExecutionID string         `json:"execution_id"`
	StepID      string         `json:"step_id"`
	Attempt     int            `json:"attempt"`
	Fence       uint64         `json:"fence"`
	Success     bool           `json:"success"`
	Payload     map[string]any `json:"payload,omitempty"`
	ErrorCode   string         `json:"error_code,omitempty"`
	ReceivedAt  time.Time      `json:"received_at"`
	Signature   string         `json:"signature"`
}

func Sign(v any, secret string) string {
	b, _ := json.Marshal(v)
	h := sha256.Sum256(append([]byte(secret), b...))
	return hex.EncodeToString(h[:])
}
func Verify(v any, secret, sig string) bool { return Sign(v, secret) == sig }
func NormalizeAction(a domain.Action) domain.Action {
	if a.TimeoutSeconds <= 0 {
		a.TimeoutSeconds = 30
	}
	if a.MaxAttempts <= 0 {
		a.MaxAttempts = 3
	}
	if a.Payload == nil {
		a.Payload = map[string]any{}
	}
	return a
}
func IsRetryable(code string) bool {
	switch code {
	case "timeout", "unavailable", "busy", "transport_error":
		return true
	default:
		return false
	}
}
func ValidateCallback(c Callback) bool {
	return c.ExecutionID != "" && c.StepID != "" && c.Attempt > 0 && c.Fence > 0
}
