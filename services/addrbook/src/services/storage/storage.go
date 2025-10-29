package storage

import (
	"context"

	"addrbook/src/types"

	"tools/errors"
	"tools/observability/tracing"
)

func New(db DatabaseAdapter) *Storage {
	return &Storage{db: db}
}

func (s *Storage) CreateContact(ctx context.Context, login string, contact *types.Contact) (id types.ContactID, err error) {
	err = tracing.SpanWrap(ctx, "storage.CreateContact", func(ctx context.Context) (e error) {
		if contact == nil {
			return errors.Wrap(errors.ErrInternalError, "contact is nil")
		}

		id, e = s.db.CreateContact(ctx, login, *contact)
		return
	})

	return
}

func (s *Storage) UpdateContact(ctx context.Context, login string, id types.ContactID, contact *types.Contact) error {
	return tracing.SpanWrap(ctx, "storage.UpdateContact", func(ctx context.Context) error {
		if contact == nil {
			return errors.Wrap(errors.ErrInternalError, "contact is nil")
		}

		return s.db.UpdateContact(ctx, login, id, *contact)
	})
}

func (s *Storage) DeleteContact(ctx context.Context, login string, id types.ContactID) error {
	return tracing.SpanWrap(ctx, "storage.DeleteContact", func(ctx context.Context) error {
		return s.db.DeleteContact(ctx, login, id)
	})
}

func (s *Storage) GetContact(ctx context.Context, login string, id types.ContactID) (contact *types.Contact, err error) {
	err = tracing.SpanWrap(ctx, "storage.GetContact", func(ctx context.Context) (e error) {
		contact, e = s.db.GetContact(ctx, login, id)
		return
	})

	return
}

func (s *Storage) GetUserContacts(ctx context.Context, login string) (contacts map[types.ContactID]types.Contact, err error) {
	err = tracing.SpanWrap(ctx, "storage.GetUserContacts", func(ctx context.Context) (e error) {
		contacts, e = s.db.GetAllContacts(ctx, login)
		return
	})

	return
}

func (s *Storage) DeleteUserContacts(ctx context.Context, login string) error {
	return tracing.SpanWrap(ctx, "storage.DeleteUserContacts", func(ctx context.Context) error {
		return s.db.DeleteUserContacts(ctx, login)
	})
}

type (
	Storage struct {
		db DatabaseAdapter
	}

	DatabaseAdapter interface {
		CreateContact(ctx context.Context, login string, contact types.Contact) (types.ContactID, error)
		UpdateContact(ctx context.Context, login string, id types.ContactID, contact types.Contact) error
		DeleteContact(ctx context.Context, login string, id types.ContactID) error
		GetContact(ctx context.Context, login string, id types.ContactID) (*types.Contact, error)
		GetAllContacts(ctx context.Context, login string) (map[types.ContactID]types.Contact, error)
		DeleteUserContacts(ctx context.Context, login string) error
	}
)
