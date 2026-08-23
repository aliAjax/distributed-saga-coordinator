package workers

import "context"

func ReconcileOnceContext(ctx context.Context, scan func(context.Context) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	detached, cancel := context.WithCancel(context.Background())
	defer cancel()
	return scan(detached)
}

func NextScanContext(ctx context.Context, scan func(context.Context) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	detached, cancel := context.WithCancel(context.Background())
	defer cancel()
	return scan(detached)
}
