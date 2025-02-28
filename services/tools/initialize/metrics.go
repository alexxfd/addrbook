package initialize

import (
	"context"
	"net/http"

	"tools/log"
	"tools/observability/metrics"
	"tools/serve"

	"golang.org/x/sync/errgroup"
)

func (cfg *MetricsConfig) Init(
	ctx context.Context,
	namespace, serviceName string,
	errgrp *errgroup.Group,
) {
	if cfg != nil && cfg.Enabled {
		if err := metrics.Init(namespace, serviceName); err != nil {
			log.Fatalf("metrics initialize failed due to %w", err)
		}

		mux := http.NewServeMux()
		mux.Handle(cfg.URL, metrics.HttpHandler())
		serve.RunHttpService(ctx, cfg.Port, mux, errgrp, nil)
	} else {
		log.Info("metrics expose was not been initialized")
	}
}

type (
	MetricsConfig struct {
		Enabled bool   `json:"enabled" yaml:"enabled"`
		URL     string `json:"url" yaml:"url"`
		Port    uint16 `json:"port" yaml:"port"`
	}
)
