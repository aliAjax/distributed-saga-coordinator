package domain

import "time"

type RetryPolicy struct {
	MaxAttempts  int
	InitialDelay time.Duration
	MaxDelay     time.Duration
	Multiplier   float64
}

func DefaultRetryPolicy() RetryPolicy {
	return RetryPolicy{MaxAttempts: 3, InitialDelay: 100 * time.Millisecond, MaxDelay: 10 * time.Second, Multiplier: 2}
}
func (p RetryPolicy) Delay(attempt int) time.Duration {
	if attempt <= 0 {
		return 0
	}
	d := p.InitialDelay
	for i := 1; i < attempt; i++ {
		d = time.Duration(float64(d) * p.Multiplier)
		if p.MaxDelay > 0 && d > p.MaxDelay {
			return p.MaxDelay
		}
	}
	return d
}
func (p RetryPolicy) Allows(attempt int) bool {
	return attempt > 0 && (p.MaxAttempts <= 0 || attempt <= p.MaxAttempts)
}

type StepOutcome struct {
	ExecutionID string
	StepID      string
	Attempt     int
	Status      StepStatus
	Error       string
	StartedAt   time.Time
	FinishedAt  time.Time
}

func (o StepOutcome) Duration() time.Duration {
	if o.FinishedAt.Before(o.StartedAt) {
		return 0
	}
	return o.FinishedAt.Sub(o.StartedAt)
}
func (o StepOutcome) Retryable() bool { return o.Status == StepFailed && o.Error != "" }
