package gateway

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"

	"test_service/src/auth"
	"test_service/src/generated/swagger/gateway"
	"test_service/src/log"
	"test_service/src/observability/metrics"
	"test_service/src/observability/tracing"
	"test_service/src/types"

	"github.com/go-faster/errors"
	"github.com/ogen-go/ogen/middleware"
	"golang.org/x/sync/errgroup"
)

// Запуск HTTP-сервера gateway. При успешном запуске будет работать до отмены контекста
func RunService(
	ctx context.Context,
	servicePort uint16,
	addrbookHandler AddrbookHandler,
	contactsHandler ContactsHandler,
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

	authorizationMw := func(req middleware.Request, next middleware.Next) (resp middleware.Response, err error) {
		if authHeader, ok := req.Params.Header(authorizationHeader); ok {
			if tokenParam, ok := authHeader.(gateway.OptString); ok && tokenParam.Set {
				req.SetContext(auth.WithToken(req.Context, auth.Token(tokenParam.Value)))
			}
		}

		resp, err = next(req)
		return
	}

	impl := &handlerImpl{
		addrbookHandler: addrbookHandler,
		contactsHandler: contactsHandler,
		eventsHandler:   eventsHandler,
	}

	srvHandler, err := gateway.NewServer(
		impl,
		gateway.WithMiddleware(observabilityMw, authorizationMw),
		gateway.WithTracerProvider(tracing.GetNativeTraceProvider()),
	)
	if err != nil {
		log.Fatalf("unable to create HTTP service handler due to %w", err.Error())
	}

	runHttpService(ctx, "main_service", servicePort, srvHandler, errgrp, tlsCfg)
}

// Запуск сервиса выдачи метрик и probe-ов
// TODO addrbook: вынести из пакета gateway
func RunMetricsService(
	ctx context.Context,
	servicePort uint16,
	metricsPath string,
	handler http.Handler,
	errgrp *errgroup.Group,
	tlsCfg *tls.Config,
) {
	mux := http.NewServeMux()
	mux.Handle(metricsPath, handler)

	runHttpService(
		ctx,
		"observabilityService",
		servicePort,
		mux,
		errgrp,
		nil,
	)
}

// TODO addrbook: вынести из пакета gateway
func runHttpService(
	ctx context.Context,
	serviceName string,
	servicePort uint16,
	handler http.Handler,
	errgrp *errgroup.Group,
	tlsCfg *tls.Config,
) {
	var (
		listener net.Listener
		err      error

		srvHost = fmt.Sprintf(":%d", servicePort)
	)
	if tlsCfg != nil {
		listener, err = tls.Listen("tcp", srvHost, tlsCfg)
	} else {
		listener, err = net.Listen("tcp", srvHost)
	}

	if err != nil {
		log.Fatalf("unable to start listening due to: %s", err.Error())
	}

	defer func(cl io.Closer) {
		if err := cl.Close(); err != nil {
			log.Warnf("listener close error: %s", err.Error())
		}
	}(listener)

	srv := http.Server{
		Addr:        fmt.Sprintf(":%d", servicePort),
		BaseContext: func(_ net.Listener) context.Context { return ctx },
		Handler:     handler,
	}

	prefix := fmt.Sprintf("HTTP worker %s", serviceName)

	errgrp.Go(func() error {
		log.Infof("%s starting...", prefix)
		if err := srv.Serve(listener); err != nil && err != http.ErrServerClosed {
			log.Fatalf("%s Serve: %w", prefix, err)
			return err
		}

		log.Infof("%s stopped", prefix)
		return nil
	})

	errgrp.Go(func() error {
		<-ctx.Done()

		log.Infof("%s stopping...", prefix)
		ctx, cancelTimeout := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancelTimeout()

		if err := srv.Shutdown(ctx); err != nil {
			log.Errorf("%s shutdown: %w", prefix, err)
			if errClose := srv.Close(); errClose != nil {
				log.Errorf("%s close: %w", prefix, err)
			}

			return err
		}

		log.Debugf("%s stopper was finished", prefix)
		return nil
	})
}

const (
	authorizationHeader = "X-Authorization-Token"
)
