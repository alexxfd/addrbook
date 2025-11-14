package grpc

import (
	"context"
	"crypto/tls"

	"addrbook/src/types"

	"api/generated/grpc/addrbook"
	"tools/errors"
	"tools/infrastructure/grpc"
	"tools/log"
	toolsTypes "tools/types"

	"golang.org/x/sync/errgroup"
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
	id, err := srv.handler.CreateContact(ctx, req.GetLogin(), contactProtoToDTO(req.GetContact()))
	return &addrbook.CreateContactResponse{ContactId: id[:]}, err
}

func (srv handlerImpl) GetContact(
	ctx context.Context,
	req *addrbook.GetContactRequest,
) (*addrbook.GetContactResponse, error) {
	resp := &addrbook.GetContactResponse{}
	contactID, err := toolsTypes.ParseUUIDBytes(req.GetContactId())
	if err != nil {
		return resp, errors.Wrap(err, "invalid contact ID")
	}

	contactDTO, err := srv.handler.GetContact(ctx, req.GetLogin(), types.ContactID(contactID))
	if err == nil {
		resp.Contact = &addrbook.ContactWithID{
			ContactId: req.GetContactId(),
			Contact:   contactDtoToProto(contactDTO),
		}
	}

	return resp, err
}

func (srv handlerImpl) GetContactList(
	ctx context.Context,
	req *addrbook.GetContactListRequest,
) (*addrbook.GetContactListResponse, error) {
	resp := &addrbook.GetContactListResponse{}
	contactListDTO, err := srv.handler.GetUserContacts(ctx, req.GetLogin())
	if err != nil {
		return resp, err
	}

	resp.Contacts = make([]*addrbook.ContactWithID, 0, len(contactListDTO))
	for id, contact := range contactListDTO {
		newContact := &addrbook.ContactWithID{
			ContactId: id[:],
			Contact:   contactDtoToProto(&contact),
		}
		resp.Contacts = append(resp.Contacts, newContact)
	}

	return resp, err
}

func (srv handlerImpl) DeteteContact(
	ctx context.Context,
	req *addrbook.DeteteContactRequest,
) (*addrbook.DeteteContactResponse, error) {
	var err error
	switch contactID, errParse := toolsTypes.ParseUUIDBytes(req.GetContactId()); errParse {
	case nil:
		err = srv.handler.DeleteContact(ctx, req.GetLogin(), types.ContactID(contactID))
	default:
		err = errors.Wrap(errParse, "invalid contact ID")
	}

	return &addrbook.DeteteContactResponse{}, err
}

func (srv handlerImpl) UpdateContact(
	ctx context.Context,
	req *addrbook.UpdateContactRequest,
) (*addrbook.UpdateContactResponse, error) {
	var err error
	switch contactID, errParse := toolsTypes.ParseUUIDBytes(req.GetContactId()); errParse {
	case nil:
		err = srv.handler.UpdateContact(ctx, req.GetLogin(), types.ContactID(contactID), contactProtoToDTO(req.GetContact()))
	default:
		err = errors.Wrap(errParse, "invalid contact ID")
	}

	return &addrbook.UpdateContactResponse{}, err
}

func (srv handlerImpl) DeteteUserContacts(
	ctx context.Context,
	req *addrbook.DeteteUserContactsRequest,
) (*addrbook.DeteteUserContactsResponse, error) {
	return &addrbook.DeteteUserContactsResponse{}, srv.handler.DeleteUserContacts(ctx, req.GetLogin())
}

func contactProtoToDTO(contact *addrbook.Contact) *types.Contact {
	if contact == nil {
		return nil
	}

	phoneNumbers := make([]types.PhoneNumber, 0, len(contact.PhoneNumbers))
	for _, phone := range contact.PhoneNumbers {
		phoneNumbers = append(phoneNumbers, types.PhoneNumber{Tag: phone.GetTag(), Number: phone.GetNumber()})
	}

	return &types.Contact{
		FirstName:  contact.FirstName,
		LastName:   contact.LastName,
		MiddleName: contact.MiddleName,
		Address:    contact.Address,
		Phones:     phoneNumbers,
	}
}

func contactDtoToProto(contact *types.Contact) *addrbook.Contact {
	if contact == nil {
		return nil
	}

	phoneNumbers := make([]*addrbook.ContactPhoneNumber, 0, len(contact.Phones))
	for _, phone := range contact.Phones {
		phoneNumbers = append(phoneNumbers, &addrbook.ContactPhoneNumber{Tag: phone.Tag, Number: phone.Number})
	}

	return &addrbook.Contact{
		FirstName:    contact.FirstName,
		LastName:     contact.LastName,
		MiddleName:   contact.MiddleName,
		Address:      contact.Address,
		PhoneNumbers: phoneNumbers,
	}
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
