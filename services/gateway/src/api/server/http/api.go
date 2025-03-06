package http

import (
	"context"
	"crypto/tls"
	"time"

	"api/generated/swagger/gateway"
	"tools/infrastructure/http"
	"tools/log"
	"tools/observability/metrics"
	"tools/observability/tracing"

	"github.com/ogen-go/ogen/middleware"
	"golang.org/x/sync/errgroup"
)

// Запуск HTTP-сервера gateway. При успешном запуске будет работать до отмены контекста
func RunService(
	ctx context.Context,
	servicePort uint16,
	addrbookHandler AddrbookHandler,
	authHandler AuthHandler,
	eventsHandler EventsHandler,
	errgrp *errgroup.Group,
	tlsCfg *tls.Config,
) {
	observabilityMw := func(req middleware.Request, next middleware.Next) (resp middleware.Response, err error) {
		t0 := time.Now()
		resp, err = next(req)
		metrics.HandleIncomingHttpRequest(req.Raw.Method, req.Raw.URL.Path, getHttpCode(err), time.Now().Sub(t0))

		if err != nil {
			log.Errorf("request %s failed due to %s", req.OperationName, err.Error())
		}

		return
	}

	impl := &handlerImpl{
		addrbookHandler: addrbookHandler,
		authHandler:     authHandler,
		eventsHandler:   eventsHandler,
	}

	srvHandler, err := gateway.NewServer(
		impl,
		gateway.WithMiddleware(observabilityMw),
		gateway.WithTracerProvider(tracing.GetNativeTraceProvider()),
	)
	if err != nil {
		log.Fatalf("unable to create HTTP service handler due to %w", err.Error())
	}

	http.RunService(ctx, servicePort, srvHandler, errgrp, tlsCfg)
}

const (
	authorizationHeader = "X-Authorization-Token"
)
