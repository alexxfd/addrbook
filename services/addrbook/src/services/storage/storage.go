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
	err = tracing.SpanWrap(ctx, "storage.CreateContact", func(ctx context.Context) error {
		return errors.Wrap(errors.ErrNotImplemented, "method storage.CreateContact was not implemented")
	})

	return
}

func (s *Storage) UpdateContact(ctx context.Context, login string, id types.ContactID, contact *types.Contact) error {
	return tracing.SpanWrap(ctx, "storage.UpdateContact", func(ctx context.Context) error {
		return errors.Wrap(errors.ErrNotImplemented, "method storage.UpdateContact was not implemented")
	})
}

func (s *Storage) DeleteContact(ctx context.Context, login string, contactID types.ContactID) error {
	return tracing.SpanWrap(ctx, "storage.DeleteContact", func(ctx context.Context) error {
		return errors.Wrap(errors.ErrNotImplemented, "method storage.DeleteContact was not implemented")
	})
}

func (s *Storage) GetContact(ctx context.Context, login string, contactID types.ContactID) (contact *types.Contact, err error) {
	err = tracing.SpanWrap(ctx, "storage.GetContact", func(ctx context.Context) error {
		return errors.Wrap(errors.ErrNotImplemented, "method storage.GetContact was not implemented")
	})

	return
}

func (s *Storage) GetUserContacts(ctx context.Context, login string) (contacts map[types.ContactID]types.Contact, err error) {
	err = tracing.SpanWrap(ctx, "storage.GetUserContacts", func(ctx context.Context) error {
		return errors.Wrap(errors.ErrNotImplemented, "method storage.GetUserContacts was not implemented")
	})

	return
}

func (s *Storage) DeleteUserContacts(ctx context.Context, login string) error {
	return tracing.SpanWrap(ctx, "storage.DeleteUserContacts", func(ctx context.Context) error {
		return errors.Wrap(errors.ErrNotImplemented, "method storage.DeleteUserContacts was not implemented")
	})
}


/*
func (s Storage) StoreEvent(ctx context.Context, ev *types.EventDTO) error {
	return tracing.SpanWrap(ctx, "storage.StoreEvent", func(ctx context.Context) error {
		if ev == nil {
			return errors.Wrap(errors.ErrInternalError, "nil event")
		}

		attributes := map[string]interface{}{
			"event.id":     ev.EventID,
			"event.ts":     ev.Ts,
			"event.action": ev.Action,
			"user.login":   ev.UserLogin,
		}
		tracing.AddEventToSpan(ctx, "new event", attributes)
		return s.db.StoreEvent(ctx, ev)
	})
}

func (s Storage) GetEventsLog(
	ctx context.Context,
	login string,
	firstEventTs *time.Time,
	eventsCount uint64,
) ([]types.EventDTO, error) {
	var list []types.EventDTO

	err := tracing.SpanWrap(ctx, "storage.GetEventsLog", func(ctx context.Context) (err error) {
		attributes := map[string]interface{}{
			"login":          login,
			"first_event_ts": "<nil>",
			"events_count":   eventsCount,
		}
		if firstEventTs != nil {
			attributes["first_event_ts"] = firstEventTs
		}

		tracing.AddEventToSpan(ctx, "incoming request", attributes)

		list, err = s.db.GetEventsLog(ctx, login, firstEventTs, eventsCount)
		return err
	})

	return list, err
}*/

type (
	Storage struct {
		db DatabaseAdapter
	}

	DatabaseAdapter interface {
		// TODO addrbook: запилить методы
		// 1) Добавление контакта (логин может быть уже создан, а может и нет)
		// 2) Удаление контакта (? удалить логин, если там не остаётся контактов ?)
		// 3) Обновление контакта по логину и ID контакта
		// 4) Считывание списка контактов логина
	}
)
