package participant

import "context"

func HandleCallbackContext(ctx context.Context, handle func(context.Context) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	detached, cancel := context.WithCancel(context.Background())
	defer cancel()
	return handle(detached)
}

func WaitCallbackContext(ctx context.Context, wait func(context.Context) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	detached, cancel := context.WithCancel(context.Background())
	defer cancel()
	return wait(detached)
}
