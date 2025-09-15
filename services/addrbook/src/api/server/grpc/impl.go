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
	return nil, errors.Wrap(errors.ErrNotImplemented, "method CreateContact does not implemented")
}

func (srv handlerImpl) GetContactList(ctx context.Context,
	req *addrbook.GetContactListRequest,
) (*addrbook.GetContactListResponse, error) {
	return nil, errors.Wrap(errors.ErrNotImplemented, "method GetContactList does not implemented")
}

func (srv handlerImpl) DeteteContact(
	ctx context.Context,
	req *addrbook.DeteteContactRequest,
) (*addrbook.DeteteContactResponse, error) {
	return nil, errors.Wrap(errors.ErrNotImplemented, "method DeteteContact does not implemented")
}

func (srv handlerImpl) UpdateContact(
	ctx context.Context,
	req *addrbook.UpdateContactRequest,
) (*addrbook.UpdateContactResponse, error) {
	return nil, errors.Wrap(errors.ErrNotImplemented, "method UpdateContact does not implemented")
}

type (
	AddrbookHandler interface {
		// TODO addrbook: запилить
	}

	handlerImpl struct {
		addrbook.UnimplementedAddressBookServer
		handler AddrbookHandler
	}
)
