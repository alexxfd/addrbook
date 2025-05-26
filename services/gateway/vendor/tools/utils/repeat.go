package utils

import (
	"context"
	"time"
)

func Repeat(
	ctx context.Context,
	tickDuration time.Duration,
	handler func(context.Context) error,
) error {
	var err error
	if err = handler(ctx); err == nil {
		return nil
	}

	ticker := time.NewTicker(tickDuration)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if err = handler(ctx); err == nil {
				return nil
			}
		case <-ctx.Done():
			return err
		}
	}

	return err
}
