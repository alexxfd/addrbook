package gateway

import (
	"context"

	"test_service/src/generated/swagger/gateway"
	"test_service/src/types"
)

func (impl *handlerImpl) AccessUsersLoginDelete(ctx context.Context, params gateway.AccessUsersLoginDeleteParams) error {
	return types.ErrNotImplemented
}

func (impl *handlerImpl) AddrbookContactCreate(ctx context.Context, req *gateway.Contact, params gateway.AddrbookContactCreateParams) (*gateway.AddrbookContactCreateCreated, error) {
	return nil, types.ErrNotImplemented
}

func (impl *handlerImpl) AddrbookContactDelete(ctx context.Context, params gateway.AddrbookContactDeleteParams) error {
	return types.ErrNotImplemented
}

func (impl *handlerImpl) AddrbookContactGet(ctx context.Context, params gateway.AddrbookContactGetParams) (gateway.ContactList, error) {
	return nil, types.ErrNotImplemented
}

func (impl *handlerImpl) EventsList(ctx context.Context, params gateway.EventsListParams) ([]gateway.Event, error) {
	return nil, types.ErrNotImplemented
}

func (impl *handlerImpl) Login(ctx context.Context, req *gateway.LoginReq) (*gateway.LoginOK, error) {
	return nil, types.ErrNotImplemented
}

func (impl *handlerImpl) Logout(ctx context.Context, params gateway.LogoutParams) error {
	return types.ErrNotImplemented
}

func (impl *handlerImpl) UserCreate(ctx context.Context, req *gateway.UserCreateReq, params gateway.UserCreateParams) (*gateway.UserCreateCreated, error) {
	return nil, types.ErrNotImplemented
}

func (impl *handlerImpl) UsersList(ctx context.Context, params gateway.UsersListParams) ([]string, error) {
	return nil, types.ErrNotImplemented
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
	AddrbookHandler interface{}
	ContactsHandler interface{}
	EventsHandler   interface{}

	handlerImpl struct {
		addrbookHandler AddrbookHandler
		contactsHandler ContactsHandler
		eventsHandler   EventsHandler
	}
)
