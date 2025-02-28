package http

import (
	"context"
	netHTTP "net/http"

	"api/generated/swagger/gateway"
	"tools/errors"
)

func (impl *handlerImpl) AccessUsersLoginDelete(ctx context.Context, params gateway.AccessUsersLoginDeleteParams) error {
	return errors.ErrNotImplemented
}

func (impl *handlerImpl) AddrbookContactCreate(ctx context.Context, req *gateway.Contact, params gateway.AddrbookContactCreateParams) (*gateway.AddrbookContactCreateCreated, error) {
	return nil, errors.ErrNotImplemented
}

func (impl *handlerImpl) AddrbookContactDelete(ctx context.Context, params gateway.AddrbookContactDeleteParams) error {
	return errors.ErrNotImplemented
}

func (impl *handlerImpl) AddrbookContactGet(ctx context.Context, params gateway.AddrbookContactGetParams) (gateway.ContactList, error) {
	return nil, errors.ErrNotImplemented
}

func (impl *handlerImpl) AddrbookContactUpdate(ctx context.Context, request *gateway.Contact, params gateway.AddrbookContactUpdateParams) error {
	return errors.ErrNotImplemented
}

func (impl *handlerImpl) EventsList(ctx context.Context, params gateway.EventsListParams) ([]gateway.Event, error) {
	return nil, errors.ErrNotImplemented
}

func (impl *handlerImpl) Login(ctx context.Context, req *gateway.LoginReq) (*gateway.LoginOK, error) {
	return nil, errors.ErrNotImplemented
}

func (impl *handlerImpl) Logout(ctx context.Context, params gateway.LogoutParams) error {
	return errors.ErrNotImplemented
}

func (impl *handlerImpl) UserCreate(ctx context.Context, req *gateway.UserCreateReq, params gateway.UserCreateParams) (*gateway.UserCreateCreated, error) {
	return nil, errors.ErrNotImplemented
}

func (impl *handlerImpl) UsersList(ctx context.Context, params gateway.UsersListParams) ([]string, error) {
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

func getHttpCode(err error) int {
	switch errors.ErrorCause(err) {
	case nil:
		return netHTTP.StatusOK
	case errors.ErrInvalidArgument:
		return netHTTP.StatusBadRequest
	case errors.ErrUnauthorized:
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
	AuthHandler     interface{}
	EventsHandler   interface{}

	handlerImpl struct {
		addrbookHandler AddrbookHandler
		authHandler     AuthHandler
		eventsHandler   EventsHandler
	}
)
