package outbox_inbox

import (
	"context"
	"math"
	"time"
)

type RetryPolicy struct {
	MaxAttempts int
	Initial     time.Duration
	MaxDelay    time.Duration
	Multiplier  float64
}

func DefaultRetry() RetryPolicy {
	return RetryPolicy{MaxAttempts: 5, Initial: 100 * time.Millisecond, MaxDelay: 5 * time.Second, Multiplier: 2}
}
func (p RetryPolicy) Delay(attempt int) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	d := float64(p.Initial) * math.Pow(p.Multiplier, float64(attempt-1))
	if time.Duration(d) > p.MaxDelay {
		return p.MaxDelay
	}
	return time.Duration(d)
}
func Run(ctx context.Context, p RetryPolicy, fn func(context.Context) error) error {
	var err error
	for i := 1; i <= p.MaxAttempts; i++ {
		if err = fn(ctx); err == nil {
			return nil
		}
		t := time.NewTimer(p.Delay(i))
		select {
		case <-ctx.Done():
			t.Stop()
			return ctx.Err()
		case <-t.C:
		}
	}
	return err
}
