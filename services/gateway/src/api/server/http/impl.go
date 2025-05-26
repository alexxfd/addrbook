package http

import (
	"context"
	netHTTP "net/http"

	"gateway/src/auth"
	"gateway/src/types"

	"api/generated/swagger/gateway"
	"tools/errors"
	"tools/observability/tracing"
)

// Addrbook
func (impl *handlerImpl) AddrbookContactCreate(ctx context.Context, req *gateway.Contact, params gateway.AddrbookContactCreateParams) (*gateway.AddrbookContactCreateCreated, error) {
	ctx = ctxWithOperationID(ctx, params.XOperationID)
	return nil, errors.ErrNotImplemented
}

func (impl *handlerImpl) AddrbookContactDelete(ctx context.Context, params gateway.AddrbookContactDeleteParams) error {
	ctx = ctxWithOperationID(ctx, params.XOperationID)
	return errors.ErrNotImplemented
}

func (impl *handlerImpl) AddrbookContactGet(ctx context.Context, params gateway.AddrbookContactGetParams) (gateway.ContactList, error) {
	ctx = ctxWithOperationID(ctx, params.XOperationID)
	return nil, errors.ErrNotImplemented
}

func (impl *handlerImpl) AddrbookContactUpdate(ctx context.Context, request *gateway.Contact, params gateway.AddrbookContactUpdateParams) error {
	ctx = ctxWithOperationID(ctx, params.XOperationID)
	return errors.ErrNotImplemented
}

// Authenticator
func (impl *handlerImpl) Login(
	ctx context.Context,
	req *gateway.LoginReq,
	params gateway.LoginParams,
) (*gateway.LoginOK, error) {
	ctx = ctxWithOperationID(ctx, params.XOperationID)
	token, err := impl.authHandler.Login(ctx, req.Username, req.Password)
	if err != nil {
		return nil, err
	}

	return &gateway.LoginOK{XAuthorizationToken: token.String()}, nil
}

func (impl *handlerImpl) Logout(ctx context.Context, params gateway.LogoutParams) error {
	ctx = ctxWithOperationID(ctx, params.XOperationID)
	return impl.authHandler.Logout(ctxWithToken(ctx, params.XAuthorizationToken))
}

func (impl *handlerImpl) AccessUsersLoginDelete(
	ctx context.Context,
	params gateway.AccessUsersLoginDeleteParams,
) error {
	ctx = ctxWithOperationID(ctx, params.XOperationID)
	return impl.authHandler.UserDelete(
		ctxWithToken(ctx, params.XAuthorizationToken),
		params.Login,
	)
}

func (impl *handlerImpl) UserCreate(
	ctx context.Context,
	req *gateway.UserCreateReq,
	params gateway.UserCreateParams,
) error {
	ctx = ctxWithOperationID(ctx, params.XOperationID)
	return impl.authHandler.UserCreate(
		ctxWithToken(ctx, params.XAuthorizationToken),
		req.Login,
		req.Password,
	)
}

func (impl *handlerImpl) UsersLoginList(ctx context.Context, params gateway.UsersLoginListParams) ([]string, error) {
	ctx = ctxWithOperationID(ctx, params.XOperationID)
	return impl.authHandler.UsersLoginList(ctxWithToken(ctx, params.XAuthorizationToken))
}

// Events list
func (impl *handlerImpl) EventsList(ctx context.Context, params gateway.EventsListParams) ([]gateway.Event, error) {
	ctx = ctxWithOperationID(ctx, params.XOperationID)
	// // First event number to read. On absence, events will be read since begin.
	// FirstNumber OptUint64
	// // Events count to read. On absence, all events since first_number will be read.
	// Count OptUint64
	return nil, errors.ErrNotImplemented
}

func (h handlerImpl) NewError(ctx context.Context, err error) *gateway.ErrorResponseStatusCode {
	if err == nil {
		return nil
	}

	return &gateway.ErrorResponseStatusCode{
		StatusCode: getHttpCode(err),
		Response: gateway.ErrorResponse{
			What: err.Error(),
		},
	}
}

func ctxWithOperationID(ctx context.Context, id gateway.OptUUID) context.Context {
	var operationID tracing.OperationID

	if id.Set {
		operationID = tracing.OperationID(id.Value)
	} else {
		operationID = tracing.NewOperationID()
	}

	return tracing.ContextWithOperationID(ctx, operationID)
}

func ctxWithToken(ctx context.Context, token gateway.OptString) context.Context {
	if token.Set {
		return auth.WithToken(ctx, types.Token(token.Value))
	}

	return ctx
}

func getHttpCode(err error) int {
	switch errors.Cause(err) {
	case nil:
		return netHTTP.StatusOK
	case errors.ErrInvalidArgument:
		return netHTTP.StatusBadRequest
	case errors.ErrUnauthenticated:
		return netHTTP.StatusUnauthorized
	case errors.ErrAccessDenied:
		return netHTTP.StatusForbidden
	case errors.ErrNotFound:
		return netHTTP.StatusNotFound
	case errors.ErrAlreadyExists:
		return netHTTP.StatusConflict
	case errors.ErrInternalError:
		return netHTTP.StatusInternalServerError
	case errors.ErrNotImplemented:
		return netHTTP.StatusNotImplemented
	default:
		return netHTTP.StatusInternalServerError
	}
}

type (
	// TODO addrbook: прописать интерфейсы
	AddrbookHandler interface{}

	AuthHandler interface {
		Login(ctx context.Context, login, password string) (types.Token, error)
		Logout(ctx context.Context) error
		UserDelete(ctx context.Context, login string) error
		UserCreate(ctx context.Context, login, password string) error
		UsersLoginList(ctx context.Context) ([]string, error)
	}

	EventsHandler interface{}

	handlerImpl struct {
		addrbookHandler AddrbookHandler
		authHandler     AuthHandler
		eventsHandler   EventsHandler
	}
)
