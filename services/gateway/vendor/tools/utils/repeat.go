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
	if err := handler(ctx); err == nil {
		return nil
	}

	ticker := time.NewTicker(tickDuration)
	defer ticker.Stop()

	var err error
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
}
