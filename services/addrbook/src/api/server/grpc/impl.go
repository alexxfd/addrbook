package grpc

import (
	"context"
	"crypto/tls"

	// "addrbook/src/types"

	"api/generated/grpc/addrbook"
	"tools/errors"
	"tools/infrastructure/grpc"
	"tools/log"

	"golang.org/x/sync/errgroup"
	// "google.golang.org/protobuf/types/known/timestamppb"
)

func RunService(
	ctx context.Context,
	servicePort uint16,
	addrbookHandler AddrbookHandler,
	errgrp *errgroup.Group,
	tlsCfg *tls.Config,
) {
	if addrbookHandler == nil {
		log.Fatal("addrbook handler cannot be nil")
	}

	opts := append(make([]grpc.ServerOption, 0, 2), grpc.WithErrorConvert())

	if tlsCfg != nil {
		opts = append(opts, grpc.WithTLS(tlsCfg))
	} else {
		opts = append(opts, grpc.WithInsecure())
	}

	handler := grpc.Handler{
		Desc: &addrbook.AddressBook_ServiceDesc,
		Impl: &handlerImpl{handler: addrbookHandler},
	}

	grpc.RunService(ctx, servicePort, handler, errgrp, opts...)
}

func (srv handlerImpl) CreateContact(
	ctx context.Context,
	req *addrbook.CreateContactRequest,
) (*addrbook.CreateContactResponse, error) {
	return nil, errors.Wrap(errors.ErrNotImplemented, "method CreateContact was not implemented")
}

func (srv handlerImpl) GetContact(
	ctx context.Context,
	req *addrbook.GetContactRequest,
) (*addrbook.GetContactResponse, error) {
	return nil, errors.Wrap(errors.ErrNotImplemented, "method GetContact was not implemented")
}

func (srv handlerImpl) GetContactList(
	ctx context.Context,
	req *addrbook.GetContactListRequest,
) (*addrbook.GetContactListResponse, error) {
	return nil, errors.Wrap(errors.ErrNotImplemented, "method GetContactList was not implemented")
}

func (srv handlerImpl) DeteteContact(
	ctx context.Context,
	req *addrbook.DeteteContactRequest,
) (*addrbook.DeteteContactResponse, error) {
	return nil, errors.Wrap(errors.ErrNotImplemented, "method DeteteContact was not implemented")
}

func (srv handlerImpl) UpdateContact(
	ctx context.Context,
	req *addrbook.UpdateContactRequest,
) (*addrbook.UpdateContactResponse, error) {
	return nil, errors.Wrap(errors.ErrNotImplemented, "method UpdateContact was not implemented")
}

func (srv handlerImpl) DeteteUserContacts(
	ctx context.Context,
	req *addrbook.DeteteUserContactsRequest,
) (*addrbook.DeteteUserContactsResponse, error) {
	return nil, errors.Wrap(errors.ErrNotImplemented, "method DeteteUserContacts was not implemented")
}

type (
	AddrbookHandler interface {
		CreateContact(ctx context.Context, login string, contact *types.Contact) (types.ContactID, error)
		UpdateContact(ctx context.Context, login string, id types.ContactID, contact *types.Contact) error
		DeleteContact(ctx context.Context, login string, contactID types.ContactID) error
		GetContact(ctx context.Context, login string, contactID types.ContactID) (*types.Contact, error)
		GetUserContacts(ctx context.Context, login string) (map[types.ContactID]types.Contact, error)
		DeleteUserContacts(ctx context.Context, login string) error
	}

	handlerImpl struct {
		addrbook.UnimplementedAddressBookServer
		handler AddrbookHandler
	}
)
