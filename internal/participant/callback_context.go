package participant

import "context"

func HandleCallbackContext(ctx context.Context, handle func(context.Context) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return handle(ctx)
}

func WaitCallbackContext(ctx context.Context, wait func(context.Context) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return wait(ctx)
}
