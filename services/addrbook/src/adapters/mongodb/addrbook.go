package mongodb

import (
	"addrbook/src/types"

	"tools/errors"
	"tools/infrastructure/mongodb"
)

func New(db *mongodb.DB) *Adapter {
	return &Adapter{db: db}
}

func (a *Adapter) CreateContact(
	ctx context.Context,
	login string,
	contact *types.Contact,
) (id types.ContactID, err error) {
	err = tracing.SpanWrap(ctx, "mongodb.CreateContact", func(ctx context.Context) error {
		tracing.AddEventToSpan(ctx, "create contact", map[string]interface{}{"login": login})

		return errors.Wrap(errors.ErrNotImplemented, "CreateContact is not yet implemented")
	})

	return
}

func (a *Adapter) UpdateContact(
	ctx context.Context,
	login string,
	id types.ContactID,
	contact *types.Contact,
) error {
	return tracing.SpanWrap(ctx, "mongodb.UpdateContact", func(ctx context.Context) error {
		tracing.AddEventToSpan(
			ctx,
			"update contact",
			map[string]interface{}{
				"contact.id": id,
				"login":      login,
			},
		)

		return errors.Wrap(errors.ErrNotImplemented, "UpdateContact is not yet implemented")
	})
}

func (a *Adapter) DeleteContact(
	ctx context.Context,
	login string,
	contactID types.ContactID,
) error {
	return tracing.SpanWrap(ctx, "mongodb.DeleteContact", func(ctx context.Context) error {
		tracing.AddEventToSpan(
			ctx,
			"contact delete",
			map[string]interface{}{
				"login":      login,
				"contact.id": contactID,
			},
		)

		return errors.Wrap(errors.ErrNotImplemented, "DeleteContact is not yet implemented")
	})
}

func (a *Adapter) GetContact(
	ctx context.Context,
	login string,
	contactID types.ContactID,
) (contact *types.Contact, err error) {
	err = tracing.SpanWrap(ctx, "mongodb.GetContact", func(ctx context.Context) error {
		tracing.AddEventToSpan(
			ctx,
			"get contact",
			map[string]interface{}{
				"login":      login,
				"contact.id": contactID,
			},
		)

		return errors.Wrap(errors.ErrNotImplemented, "GetContact is not yet implemented")
	})

	return
}

func (a *Adapter) GetUserContacts(
	ctx context.Context,
	login string,
) (contactsMap map[types.ContactID]types.Contact, err error) {
	err = tracing.SpanWrap(ctx, "mongodb.GetUserContacts", func(ctx context.Context) error {
		tracing.AddEventToSpan(
			ctx,
			"get user contacts",
			map[string]interface{}{"login": login},
		)

		return errors.Wrap(errors.ErrNotImplemented, "GetUserContacts is not yet implemented")
	})

	return
}

func (a *Adapter) DeleteUserContacts(ctx context.Context, login string) error {
	return tracing.SpanWrap(ctx, "mongodb.DeleteUserContacts", func(ctx context.Context) error {
		tracing.AddEventToSpan(ctx, "mongodb.DeleteUserContacts", map[string]interface{}{"login": login})
		return errors.Wrap(errors.ErrNotImplemented, "DeleteUserContacts is not yet implemented")
	})

}

func (a *Adapter) HandleEvents(
	ctx context.Context,
	handler func(context.Context, *types.EventDTO) bool,
	limit uint64,
) error {
	return tracing.SpanWrap(ctx, "mongodb.HandleEvents", func(ctx context.Context) error {
		return errors.Wrap(errors.ErrNotImplemented, "HandleEvents is not yet implemented")
		/*return postgresql.WithTx(ctx, a.db, func(ctx context.Context, tx *postgresql.Tx) error {
			// Считывание событий с монопольной блокировкой
			notifications, err := getNotifications(ctx, tx, limit, "for update skip locked")
			if err != nil {
				return errors.Wrap(err, "get events from DB")
			}

			// Обработка событий
			var (
				wg sync.WaitGroup
				m  sync.Mutex
			)
			producedEventsNumber := make([]uint64, 0, len(notifications))

			for i := range notifications {
				wg.Add(1)
				go func(pos int) {
					defer wg.Done()

					curNotification := &notifications[pos]
					if handler(ctx, notificationToDTO(curNotification)) {
						m.Lock()
						defer m.Unlock()
						producedEventsNumber = append(producedEventsNumber, curNotification.num)
					}
				}(i)
			}

			wg.Wait()

			// Удаляем обработанные события из БД
			err = deleteNotificationsByNumber(ctx, tx, producedEventsNumber)
			return errors.Wrap(err, "handled notifications remove")
		})*/
	})
}

// TODO addrbook: запилить методы

type (
	Adapter struct {
		db *mongodb.DB
	}
)
