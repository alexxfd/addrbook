package initialize

import (
	"context"
	netHttp "net/http"

	"tools/infrastructure/http"
	"tools/log"
	"tools/observability/metrics"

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

		mux := netHttp.NewServeMux()
		mux.Handle(cfg.URL, metrics.HttpHandler())
		http.RunService(ctx, cfg.Port, mux, errgrp, nil)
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
