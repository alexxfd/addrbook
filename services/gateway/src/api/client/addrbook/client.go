package addrbook

import (
	"context"
	"crypto/tls"
	"io"

	"gateway/src/types"

	"api/generated/grpc/addrbook"
	"tools/errors"
	"tools/infrastructure/grpc"
	"tools/observability/tracing"
	toolsTypes "tools/types"
)

func New(ctx context.Context, host string, tlsCfg *tls.Config) (*Client, error) {
	opts := append(make([]grpc.ClientOption, 0, 2), grpc.WithErrorConvert())

	if tlsCfg != nil {
		opts = append(opts, grpc.WithTLS(tlsCfg))
	} else {
		opts = append(opts, grpc.WithInsecure())
	}

	grpcClient, err := grpc.GetClient(host, opts...)
	if err != nil {
		return nil, err
	}

	if err := grpc.WaitForClientReady(ctx, grpcClient); err != nil {
		grpcClient.Close()
		return nil, err
	}

	return &Client{
		client: addrbook.NewAddressBookClient(grpcClient),
		closer: grpcClient,
	}, nil
}

func (impl Client) CreateContact(
	ctx context.Context,
	login string,
	newContact *types.ContactDTO,
) (contactID types.ContactID, err error) {
	req := addrbook.CreateContactRequest{
		Login:   login,
		Contact: contactFromDTO(newContact),
	}

	resp, err := impl.client.CreateContact(ctx, &req)
	if err != nil {
		return
	}

	switch id, errParse := toolsTypes.ParseUUIDBytes(resp.GetContactId()); errParse {
	case nil:
		contactID = types.ContactID(id)
	default:
		attributes := map[string]interface{}{
			"contact_id": string(resp.GetContactId()),
		}
		tracing.AddErrorToSpan(ctx, errors.Wrap(errParse, "unable to parse created contact ID"), attributes)
		err = errors.Wrap(errors.ErrInternalError, "invalid ID of created contact")
	}

	return
}

func (impl Client) DeleteContact(
	ctx context.Context,
	login string,
	id types.ContactID,
) error {
	req := addrbook.DeteteContactRequest{Login: login, ContactId: id[:]}
	_, err := impl.client.DeteteContact(ctx, &req)
	return err
}

func (impl Client) GetContacts(
	ctx context.Context,
	login string,
) (map[types.ContactID]types.ContactDTO, error) {
	resp, err := impl.client.GetContactList(ctx, &addrbook.GetContactListRequest{Login: login})
	if err != nil {
		return nil, err
	}

	contacts := resp.GetContacts()
	res := make(map[types.ContactID]types.ContactDTO, len(contacts))
	for _, contact := range contacts {
		id, err := toolsTypes.ParseUUIDBytes(contact.GetContactId())
		if err != nil {
			attributes := map[string]interface{}{
				"contact_id": string(contact.GetContactId()),
			}
			tracing.AddErrorToSpan(ctx, errors.Wrap(err, "unable to parse received contact ID"), attributes)
			return nil, errors.Wrap(errors.ErrInternalError, "invalid ID of received contact")
		}

		res[types.ContactID(id)] = contactToDTO(contact.GetContact())
	}

	return res, nil
}

func (impl Client) UpdateContact(
	ctx context.Context,
	login string,
	contactID types.ContactID,
	contact *types.ContactDTO,
) error {
	req := addrbook.UpdateContactRequest{
		Login:     login,
		ContactId: contactID[:],
		Contact:   contactFromDTO(contact),
	}

	_, err := impl.client.UpdateContact(ctx, &req)
	return err
}

func (impl Client) Close() error {
	return impl.closer.Close()
}

func contactFromDTO(contact *types.ContactDTO) *addrbook.Contact {
	// TODO addrbook: накинуть тестов
	if contact == nil {
		return nil
	}

	res := &addrbook.Contact{
		FirstName:  contact.FirstName,
		LastName:   contact.LastName,
		MiddleName: contact.MiddleName,
		Address:    contact.Address,
	}

	phonesDTO := contact.PhoneNumbers
	res.PhoneNumbers = make([]*addrbook.ContactPhoneNumber, 0, len(phonesDTO))
	for _, num := range phonesDTO {
		phone := &addrbook.ContactPhoneNumber{Tag: num.Tag, Number: num.Number}
		res.PhoneNumbers = append(res.PhoneNumbers, phone)
	}

	return res
}

func contactToDTO(contact *addrbook.Contact) types.ContactDTO {
	// TODO addrbook: накинуть тестов
	res := types.ContactDTO{
		FirstName:  contact.GetFirstName(),
		LastName:   contact.GetLastName(),
		MiddleName: contact.GetMiddleName(),
		Address:    contact.GetAddress(),
	}

	phoneNums := contact.GetPhoneNumbers()
	res.PhoneNumbers = make([]types.PhoneDTO, 0, len(phoneNums))
	for _, num := range phoneNums {
		phoneDTO := types.PhoneDTO{Tag: num.GetTag(), Number: num.GetNumber()}
		res.PhoneNumbers = append(res.PhoneNumbers, phoneDTO)
	}

	return res
}

type (
	Client struct {
		client addrbook.AddressBookClient
		closer io.Closer
	}
)
