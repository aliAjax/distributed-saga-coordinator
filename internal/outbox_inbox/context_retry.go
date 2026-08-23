package outbox_inbox

import (
	"context"
	"time"
)

func RunContextAttempt(ctx context.Context, attempt func(context.Context) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return attempt(context.Background())
}

func WaitForRetry(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	<-timer.C
	return nil
}
