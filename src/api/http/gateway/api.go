package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"

	"test_service/src/api/http/gateway/generated"
	"test_service/src/auth"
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
		// TODO addrbook: ? упростить ?
		if authHeader, ok := req.Params.Header(authorizationHeader); ok {
			if tokenParam, ok := authHeader.(generated.OptString); ok && tokenParam.Set {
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

	srvHandler, err := generated.NewServer(
		impl,
		generated.WithMiddleware(observabilityMw, authorizationMw),
		generated.WithTracerProvider(tracing.GetNativeTraceProvider()),
	)
	if err != nil {
		log.Fatalf("unable to create HTTP service handler due to %w", err.Error())
	}

	srv := http.Server{
		Addr:        fmt.Sprintf(":%d", servicePort),
		BaseContext: func(_ net.Listener) context.Context { return ctx },
		Handler:     srvHandler,
	}

	runHttpService(ctx, "main_service", srv, errgrp)
}

// Запуск сервиса выдачи метрик и probe-ов
func RunMetricsService(
	ctx context.Context,
	servicePort uint16,
	metricsPath string,
	handler http.Handler,
	errgrp *errgroup.Group,
) {
	mux := http.NewServeMux()
	mux.Handle(metricsPath, handler)

	srv := http.Server{
		Addr:        fmt.Sprintf(":%d", servicePort),
		BaseContext: func(_ net.Listener) context.Context { return ctx },
		Handler:     mux,
	}

	runHttpService(ctx, "observabilityService", srv, errgrp)
}

func runHttpService(ctx context.Context, serviceName string, srv http.Server, errgrp *errgroup.Group) {
	prefix := fmt.Sprintf("HTTP worker %s", serviceName)
	errgrp.Go(func() error {
		log.Infof("%s starting...", prefix)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("%s ListenAndServe: %w", prefix, err)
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

func fromReaderToJson(r io.Reader) (json.RawMessage, error) {
	var res json.RawMessage
	if err := json.NewDecoder(r).Decode(&res); err != nil {
		return nil, errors.Wrap(err, "internal data deserialize")
	}

	return res, nil
}

func fromJsonToReader(m json.RawMessage) (io.Reader, error) {
	b, err := json.Marshal(m)
	if err != nil {
		return nil, errors.Wrap(err, "internal data serialize")
	}

	return bytes.NewReader(b), nil
}

func getHttpCode(err error) int {
	switch types.ErrorCause(err) {
	case nil:
		return http.StatusOK
	case types.ErrInvalidArgument:
		return http.StatusBadRequest
	case types.ErrUnauthorized:
		return http.StatusUnauthorized
	case types.ErrAccessDenied:
		return http.StatusForbidden
	case types.ErrNotFound:
		return http.StatusNotFound
	case types.ErrAlreadyExists:
		return http.StatusConflict
	case types.ErrInternalError:
		return http.StatusInternalServerError
	case types.ErrNotImplemented:
		return http.StatusNotImplemented
	default:
		return http.StatusInternalServerError
	}
}

const (
	authorizationHeader = "X-Authorization-Token"
)
