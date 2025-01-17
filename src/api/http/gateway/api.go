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
	"test_service/src/log"
	"test_service/src/observability/metrics"
	"test_service/src/observability/tracing"
	"test_service/src/types"

	"github.com/go-faster/errors"
	"golang.org/x/sync/errgroup"
)

// Запуск HTTP-сервера gateway. При успешном запуске будет работать до отмены контекста
func RunService(
	ctx context.Context,
	servicePort uint16,
	simpleHandler SimpleHandler,
	errgrp *errgroup.Group,
) {
	srvHandler, err := generated.NewServer(
		&handlerImpl{simpleHandler: simpleHandler},
		generated.WithTracerProvider(tracing.GetNativeTraceProvider()),
	)
	if err != nil {
		log.Fatalf("unable to create HTTP service handler due to %w", err.Error())
	}

	srv := http.Server{
		Addr:        fmt.Sprintf(":%d", servicePort),
		BaseContext: func(_ net.Listener) context.Context { return ctx },
		Handler:     metricsMiddleware(srvHandler),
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

func (impl *handlerImpl) SimpleEntityIDDelete(
	ctx context.Context,
	params generated.SimpleEntityIDDeleteParams,
) error {
	return tracing.SpanWrap(ctx, "handler.SimpleEntityIDDelete", func(ctx context.Context) error {
		tags := map[string]interface{}{
			"entity.id": params.EntityID,
		}
		tracing.AddTagsToSpan(ctx, tags)
		return impl.simpleHandler.Delete(ctx, params.EntityID)
	})
}

func (impl *handlerImpl) SimpleEntityIDGet(
	ctx context.Context,
	params generated.SimpleEntityIDGetParams,
) (res generated.SimpleEntityIDGetOK, err error) {
	err = tracing.SpanWrap(ctx, "handler.SimpleEntityIDGet", func(ctx context.Context) (e error) {
		tags := map[string]interface{}{
			"entity.id": params.EntityID,
		}
		tracing.AddTagsToSpan(ctx, tags)

		switch dto, errRead := impl.simpleHandler.Read(ctx, params.EntityID); errRead {
		case nil:
			res.Data, e = fromJsonToReader(dto.Payload)
		default:
			e = errRead
		}

		return
	})

	return
}

func (impl *handlerImpl) SimpleStore(
	ctx context.Context,
	req generated.SimpleStoreReq,
	params generated.SimpleStoreParams,
) error {
	return tracing.SpanWrap(ctx, "handler.SimpleStore", func(ctx context.Context) error {
		tags := map[string]interface{}{
			"entity.id": params.EntityID,
		}
		tracing.AddTagsToSpan(ctx, tags)

		payload, err := fromReaderToJson(req.Data)
		if err != nil {
			return errors.Wrap(err, "read payload")
		}

		entity := types.SimpleEntityDTO{ID: params.EntityID, Payload: payload}
		if err := impl.simpleHandler.Write(ctx, &entity); err != nil {
			return errors.Wrap(err, "entity update")
		}

		return nil
	})
}

func (impl *handlerImpl) SimpleUpdate(
	ctx context.Context,
	req generated.SimpleUpdateReq,
	params generated.SimpleUpdateParams,
) error {
	return tracing.SpanWrap(ctx, "handler.SimpleUpdate", func(ctx context.Context) error {
		tags := map[string]interface{}{
			"entity.id": params.EntityID,
		}
		tracing.AddTagsToSpan(ctx, tags)

		payload, err := fromReaderToJson(req.Data)
		if err != nil {
			return errors.Wrap(err, "read payload")
		}

		entity := types.SimpleEntityDTO{ID: params.EntityID, Payload: payload}
		if err := impl.simpleHandler.Update(ctx, &entity); err != nil {
			return errors.Wrap(err, "entity update")
		}

		return nil
	})
}

func (h handlerImpl) NewError(ctx context.Context, err error) *generated.ErrorResponseStatusCode {
	if err == nil {
		return nil
	}

	return &generated.ErrorResponseStatusCode{
		StatusCode: getHttpCode(err),
		Response: generated.ErrorResponse{
			What: err.Error(),
		},
	}
}

func (wr *respWriterWrap) Write(buf []byte) (sz int, err error) {
	if sz, err = wr.ResponseWriter.Write(buf); sz > 0 {
		wr.respSize += uint64(sz)
	}
	return
}

func (wr *respWriterWrap) WriteHeader(statusCode int) {
	wr.respCode = statusCode
	wr.ResponseWriter.WriteHeader(statusCode)
}

func metricsMiddleware(httpHandler http.Handler) http.Handler {
	if httpHandler == nil {
		httpHandler = http.DefaultServeMux
	}

	return http.HandlerFunc(
		func(wr http.ResponseWriter, r *http.Request) {
			respWriterWrapper, tsBegin := &respWriterWrap{ResponseWriter: wr}, time.Now()
			httpHandler.ServeHTTP(respWriterWrapper, r)
			metrics.HandleIncomingHttpRequest(r.Method, r.URL.Path, respWriterWrapper.respCode, time.Now().Sub(tsBegin))
		},
	)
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

type (
	SimpleHandler interface {
		Read(ctx context.Context, id uint64) (*types.SimpleEntityDTO, error)
		Write(ctx context.Context, dto *types.SimpleEntityDTO) error
		Update(ctx context.Context, dto *types.SimpleEntityDTO) error
		Delete(ctx context.Context, id uint64) error
	}

	handlerImpl struct {
		simpleHandler SimpleHandler
	}

	respWriterWrap struct {
		http.ResponseWriter
		respSize uint64
		respCode int
	}
)
