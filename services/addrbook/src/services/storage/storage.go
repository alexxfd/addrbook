package storage

import (
	"context"
	"time"

	"addrbook/src/types"

	"tools/errors"
	"tools/log"
	"tools/observability/tracing"
)

func New(db Database, pr Producer) *Storage {
	if db == nil {
		log.Fatal("Storage: database adapter cannot be nil")
	}

	if pr == nil {
		log.Fatal("Storage: producer cannot be nil")
	}

	return &Storage{db: db, pr: pr}
}

func (s *Storage) CreateContact(ctx context.Context, login string, contact *types.Contact) (id types.ContactID, err error) {
	err = tracing.SpanWrap(ctx, "storage.CreateContact", func(ctx context.Context) (e error) {
		if contact == nil {
			return errors.Wrap(errors.ErrInternalError, "contact is nil")
		}

		if id, e = s.db.CreateContact(ctx, login, *contact); e == nil {
			ev := prepareEvent(login, id)
			ev.Action = types.ActionContactCreated
			s.produceEvent(ev)
		}
		return
	})

	return
}

func (s *Storage) UpdateContact(ctx context.Context, login string, id types.ContactID, contact *types.Contact) error {
	return tracing.SpanWrap(ctx, "storage.UpdateContact", func(ctx context.Context) error {
		if contact == nil {
			return errors.Wrap(errors.ErrInternalError, "contact is nil")
		}

		if err := s.db.UpdateContact(ctx, login, id, *contact); err == nil {
			ev := prepareEvent(login, id)
			ev.Action = types.ActionContactUpdated
			s.produceEvent(ev)
		}

		return nil
	})
}

func (s *Storage) DeleteContact(ctx context.Context, login string, id types.ContactID) error {
	return tracing.SpanWrap(ctx, "storage.DeleteContact", func(ctx context.Context) error {
		if err := s.db.DeleteContact(ctx, login, id); err == nil {
			ev := prepareEvent(login, id)
			ev.Action = types.ActionContactDeleted
			s.produceEvent(ev)
		}

		return nil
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
		// TODO addrbook: ? запилить ли отдельное событие удаления контактов пользака, раз уже есть событие удаления самого пользака ?
		return s.db.DeleteUserContacts(ctx, login)
	})
}

func (s *Storage) produceEvent(ev *types.EventDTO) {
	select {
	case s.pr.WriteChan() <- ev:
	default:
	}
}

func prepareEvent(login string, contactID types.ContactID) *types.EventDTO {
	return &types.EventDTO{
		EventID:   types.NewEventID(),
		ContactID: contactID,
		Login:     login,
		Ts:        time.Now(),
	}
}

type (
	Storage struct {
		db Database
		pr Producer
	}

	Database interface {
		CreateContact(ctx context.Context, login string, contact types.Contact) (types.ContactID, error)
		UpdateContact(ctx context.Context, login string, id types.ContactID, contact types.Contact) error
		DeleteContact(ctx context.Context, login string, id types.ContactID) error
		GetContact(ctx context.Context, login string, id types.ContactID) (*types.Contact, error)
		GetAllContacts(ctx context.Context, login string) (map[types.ContactID]types.Contact, error)
		DeleteUserContacts(ctx context.Context, login string) error
	}

	Producer interface {
		WriteChan() chan<- *types.EventDTO
	}
)
