package initialize

import (
	"context"

	"tools/log"
	"tools/observability/tracing"
)

func (cfg *JaegerConfig) Init(ctx context.Context, serviceName string) {
	if cfg != nil && cfg.Enabled {
		if err := tracing.InitTracerProvider(ctx, cfg.Host, serviceName); err != nil {
			log.Fatalf("tracer initializing error: %w", err)
		}

		log.Info("jaeger was initialized")
	} else {
		log.Info("jaeger is disabled")
	}
}

type (
	JaegerConfig struct {
		Enabled bool   `json:"enabled" yaml:"enabled"`
		Host    string `json:"host" yaml:"host"`
	}
)
