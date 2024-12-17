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
	"test_service/src/types"

	"github.com/go-faster/errors"
	"github.com/ogen-go/ogen/middleware"
	"golang.org/x/sync/errgroup"
)

// Запуск HTTP-сервера gateway. При успешном запуске будет работать до отмены контекста
func RunService(
	ctx context.Context,
	servicePort uint16,
	simpleHandler SimpleHandler,
	errgrp *errgroup.Group,
) {
	impl := &handlerImpl{simpleHandler: simpleHandler}

	mw := func(req middleware.Request, next middleware.Next) (resp middleware.Response, err error) {
		resp, err = next(req)

		if err != nil {
			log.Errorf("request %s failed due to %s", req.OperationName, err.Error())
		}

		return
	}

	srvHandler, err := generated.NewServer(impl, generated.WithMiddleware(mw))
	if err != nil {
		log.Fatalf("unable to create HTTP service handler due to %v", err.Error())
	}

	srv := http.Server{
		Addr:        fmt.Sprintf(":%d", servicePort),
		BaseContext: func(_ net.Listener) context.Context { return ctx },
		Handler:     srvHandler,
	}

	errgrp.Go(func() error {
		log.Info("HTTP worker starting...")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP worker ListenAndServe: %v", err)
			return err
		}

		log.Info("HTTP worker stopped")
		return nil
	})

	errgrp.Go(func() error {
		<-ctx.Done()

		log.Info("HTTP worker stopping...")
		ctx, cancelTimeout := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancelTimeout()

		if err := srv.Shutdown(ctx); err != nil {
			log.Errorf("HTTP worker shutdown: %v", err)
			if errClose := srv.Close(); errClose != nil {
				log.Errorf("HTTP worker close: %v", err)
			}

			return err
		}

		log.Debug("HTTP worker stopper was finished")
		return nil
	})
}

func (impl *handlerImpl) SimpleEntityIDDelete(
	ctx context.Context,
	params generated.SimpleEntityIDDeleteParams,
) error {
	return impl.simpleHandler.Delete(ctx, params.EntityID)
}

func (impl *handlerImpl) SimpleEntityIDGet(
	ctx context.Context,
	params generated.SimpleEntityIDGetParams,
) (res generated.SimpleEntityIDGetOK, err error) {
	switch dto, errRead := impl.simpleHandler.Read(ctx, params.EntityID); errRead {
	case nil:
		res.Data, err = fromJsonToReader(dto.Payload)
	default:
		err = errRead
	}

	return
}

func (impl *handlerImpl) SimpleStore(
	ctx context.Context,
	req generated.SimpleStoreReq,
	params generated.SimpleStoreParams,
) error {
	payload, err := fromReaderToJson(req.Data)
	if err != nil {
		return errors.Wrap(err, "read payload")
	}

	entity := types.SimpleEntityDTO{ID: params.EntityID, Payload: payload}
	if err := impl.simpleHandler.Write(ctx, &entity); err != nil {
		return errors.Wrap(err, "entity update")
	}

	return nil
}

func (impl *handlerImpl) SimpleUpdate(
	ctx context.Context,
	req generated.SimpleUpdateReq,
	params generated.SimpleUpdateParams,
) error {
	payload, err := fromReaderToJson(req.Data)
	if err != nil {
		return errors.Wrap(err, "read payload")
	}

	entity := types.SimpleEntityDTO{ID: params.EntityID, Payload: payload}
	if err := impl.simpleHandler.Update(ctx, &entity); err != nil {
		return errors.Wrap(err, "entity update")
	}

	return nil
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
)
