package transport

import (
	"context"
	"time"
)

func ForwardRequestContext(ctx context.Context, operation func(context.Context) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return operation(context.Background())
}

func FreshOperationContext(parent context.Context, timeout time.Duration, operation func(context.Context) error) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return err
	}
	return operation(ctx)
}
