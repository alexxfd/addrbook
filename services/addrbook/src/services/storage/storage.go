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
	err = tracing.SpanWrap(ctx, "storage.CreateContact", func(ctx context.Context) error {
		if contact == nil {
			return errors.Wrap(errors.ErrInternalError, "contact is nil")
		}

		var ev *types.EventDTO
		err := s.withTx(ctx, func(ctx context.Context) error {
			newContactID, err := s.db.CreateContact(ctx, login, *contact)
			if err != nil {
				return errors.Wrap(err, "contact create")
			}

			ev = prepareEvent(login, id)
			ev.Action = types.ActionContactCreated
			if err := s.db.CreateEvent(ctx, ev); err != nil {
				ev = nil
				return errors.Wrap(err, "event creation")
			}

			id = newContactID
			return nil
		})

		if ev != nil {
			s.produceEvent(ev)
		}

		return err
	})

	return
}

func (s *Storage) UpdateContact(ctx context.Context, login string, id types.ContactID, contact *types.Contact) error {
	return tracing.SpanWrap(ctx, "storage.UpdateContact", func(ctx context.Context) error {
		if contact == nil {
			return errors.Wrap(errors.ErrInternalError, "contact is nil")
		}

		var ev *types.EventDTO

		err := s.withTx(ctx, func(ctx context.Context) error {
			if err := s.db.UpdateContact(ctx, login, id, *contact); err != nil {
				return errors.Wrap(err, "contact update")
			}

			ev = prepareEvent(login, id)
			ev.Action = types.ActionContactUpdated
			if err := s.db.CreateEvent(ctx, ev); err != nil {
				ev = nil
				return errors.Wrap(err, "event creation")
			}

			return nil
		})

		if ev != nil {
			s.produceEvent(ev)
		}

		return err
	})
}

func (s *Storage) DeleteContact(ctx context.Context, login string, id types.ContactID) error {
	return tracing.SpanWrap(ctx, "storage.DeleteContact", func(ctx context.Context) error {
		var ev *types.EventDTO

		err := s.withTx(ctx, func(ctx context.Context) error {
			if err := s.db.DeleteContact(ctx, login, id); err != nil {
				if errors.Is(err, errors.ErrNotFound) {
					// TODO addrbook: обработать
				}

				return errors.Wrap(err, "contact delete")
			}

			ev = prepareEvent(login, id)
			ev.Action = types.ActionContactDeleted
			if err := s.db.CreateEvent(ctx, ev); err != nil {
				ev = nil
				return errors.Wrap(err, "event creation")
			}

			return nil
		})

		if ev != nil {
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

func (s *Storage) withTx(ctx context.Context, h func(ctx context.Context) error) (err error) {
	var commited bool
	ctx, err := s.db.BeginTx(ctx)
	if err != nil {
		return errors.Wrap(err, "start database transaction")
	}

	defer func() {
		if commited {
			err = errors.Wrap(s.db.CommitTx(ctx), "transaction commit")
		} else {
			if errTx := s.db.AbortTx(ctx); errTx != nil {
				tracing.AddErrorToSpan(ctx, errors.Wrap(errTx, "transaction abort"), nil)
			}
		}
	}()

	if err := h(ctx); err != nil {
		return err
	}

	commited = true
	return nil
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

		CreateEvent(ctx context.Context, ev *types.EventDTO) error
		BeginTx(ctx context.Context) (ctxWitxTx context.Context, err error)
		CommitTx(ctx context.Context) error
		AbortTx(ctx context.Context) error
	}

	Producer interface {
		WriteChan() chan<- *types.EventDTO
	}
)
