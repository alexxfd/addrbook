package addrbook

import (
	"context"

	"gateway/src/auth"
	"gateway/src/types"

	"tools/errors"
	"tools/log"
	"tools/observability/tracing"
)

func New(abClient AddrbookClient, authClient AuthClient) *impl {
	if abClient == nil {
		log.Fatal("address book client cannot be nil")
	}

	if authClient == nil {
		log.Fatal("authenticator client cannot be nil")
	}

	return &impl{abClient: abClient, authClient: authClient}
}

func (i impl) CreateContact(ctx context.Context, newContact *types.ContactDTO) (types.ContactID, error) {
	var id types.ContactID

	err := tracing.SpanWrap(ctx, "addrbook.CreateContact", func(ctx context.Context) error {
		login, err := i.getUserLogin(ctx)

		if err == nil {
			id, err = i.abClient.CreateContact(ctx, login, newContact)
		}

		return err
	})

	return id, err
}

func (i impl) DeleteContact(ctx context.Context, id types.ContactID) error {
	return tracing.SpanWrap(ctx, "addrbook.DeleteContact", func(ctx context.Context) error {
		login, err := i.getUserLogin(ctx)

		if err == nil {
			err = i.abClient.DeleteContact(ctx, login, id)
		}

		return err
	})
}

func (i impl) GetContacts(ctx context.Context) (map[types.ContactID]types.ContactDTO, error) {
	var contacts map[types.ContactID]types.ContactDTO

	err := tracing.SpanWrap(ctx, "addrbook.GetContacts", func(ctx context.Context) error {
		login, err := i.getUserLogin(ctx)

		if err == nil {
			contacts, err = i.abClient.GetContacts(ctx, login)
		}

		return err
	})

	return contacts, err
}

func (i impl) UpdateContact(ctx context.Context, id types.ContactID, contact *types.ContactDTO) error {
	return tracing.SpanWrap(ctx, "addrbook.UpdateContact", func(ctx context.Context) error {
		login, err := i.getUserLogin(ctx)
		if err != nil {
			return err
		}
		return i.abClient.UpdateContact(ctx, login, id, contact)
	})
}

func (i impl) getUserLogin(ctx context.Context) (string, error) {
	token, err := tokenFromContext(ctx)
	if err != nil {
		return "", err
	}

	login, err := i.authClient.GetLoginByToken(ctx, token)
	if err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			err = errors.ErrAccessDenied
		}
	}

	return login, err
}

func tokenFromContext(ctx context.Context) (token types.Token, err error) {
	if t, ok := auth.FromContext(ctx); ok {
		token = t
	} else {
		err = errors.ErrUnauthenticated
	}

	return
}

type (
	AddrbookClient interface {
		CreateContact(ctx context.Context, login string, newContact *types.ContactDTO) (id types.ContactID, err error)
		DeleteContact(ctx context.Context, login string, id types.ContactID) error
		GetContacts(ctx context.Context, login string) (map[types.ContactID]types.ContactDTO, error)
		UpdateContact(ctx context.Context, login string, id types.ContactID, contact *types.ContactDTO) error
	}

	AuthClient interface {
		GetLoginByToken(context.Context, types.Token) (string, error)
	}

	impl struct {
		abClient   AddrbookClient
		authClient AuthClient
	}
)
