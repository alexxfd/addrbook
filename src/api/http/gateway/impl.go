package gateway

import (
	"context"

	"test_service/src/api/http/gateway/generated"
	"test_service/src/types"
)

func (impl *handlerImpl) AccessUsersLoginDelete(ctx context.Context, params generated.AccessUsersLoginDeleteParams) error {
	return types.ErrNotImplemented
}

func (impl *handlerImpl) AddrbookContactCreate(ctx context.Context, req *generated.Contact, params generated.AddrbookContactCreateParams) (*generated.AddrbookContactCreateCreated, error) {
	return nil, types.ErrNotImplemented
}

func (impl *handlerImpl) AddrbookContactDelete(ctx context.Context, params generated.AddrbookContactDeleteParams) error {
	return types.ErrNotImplemented
}

func (impl *handlerImpl) AddrbookContactGet(ctx context.Context, params generated.AddrbookContactGetParams) (generated.ContactList, error) {
	return nil, types.ErrNotImplemented
}

func (impl *handlerImpl) EventsList(ctx context.Context, params generated.EventsListParams) ([]generated.Event, error) {
	return nil, types.ErrNotImplemented
}

func (impl *handlerImpl) Login(ctx context.Context, req *generated.LoginReq) (*generated.LoginOK, error) {
	return nil, types.ErrNotImplemented
}

func (impl *handlerImpl) UserCreate(ctx context.Context, req *generated.UserCreateReq, params generated.UserCreateParams) (*generated.UserCreateCreated, error) {
	return nil, types.ErrNotImplemented
}

func (impl *handlerImpl) UsersList(ctx context.Context, params generated.UsersListParams) ([]string, error) {
	return nil, types.ErrNotImplemented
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
