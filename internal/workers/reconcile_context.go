package workers

import "context"

func ReconcileOnceContext(ctx context.Context, scan func(context.Context) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return scan(ctx)
}

func NextScanContext(ctx context.Context, scan func(context.Context) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return scan(ctx)
}
