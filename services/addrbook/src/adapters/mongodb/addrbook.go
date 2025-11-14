package mongodb

import (
	"context"
	"time"

	"addrbook/src/types"

	"tools/errors"
	"tools/infrastructure/mongodb"
	"tools/observability/tracing"
	toolsTypes "tools/types"
)

func New(db *mongodb.DB) *Adapter {
	return &Adapter{db: db}
}

func (a *Adapter) CreateContact(
	ctx context.Context,
	login string,
	contact types.Contact,
) (id types.ContactID, err error) {
	err = tracing.SpanWrap(ctx, "mongodb.CreateContact", func(ctx context.Context) error {
		newContactID := contactID(toolsTypes.NewUUID())

		tracing.AddEventToSpan(
			ctx,
			"create contact",
			map[string]interface{}{
				"contact.login": login,
				"contact.id":    newContactID,
			},
		)

		return mongodb.WithTx(ctx, a.db, func(ctx context.Context, db *mongodb.DB) error {
			if err := createContact(ctx, getContactsCollection(db), login, contactDtoToDB(contact), newContactID); err != nil {
				return errors.Wrap(err, "create contact")
			}

			if err := createEvent(ctx, getNotificationsCollection(db), newContactID, login, ActionCodeContactCreated); err != nil {
				return errors.Wrap(err, "create event")
			}

			id = types.ContactID(newContactID)
			return nil
		})
	})

	return
}

func (a *Adapter) UpdateContact(
	ctx context.Context,
	login string,
	id types.ContactID,
	contact types.Contact,
) error {
	return tracing.SpanWrap(ctx, "mongodb.UpdateContact", func(ctx context.Context) error {
		tracing.AddEventToSpan(
			ctx,
			"update contact",
			map[string]interface{}{
				"contact.id":    id,
				"contact.login": login,
			},
		)

		return mongodb.WithTx(ctx, a.db, func(ctx context.Context, db *mongodb.DB) error {
			if err := updateContact(ctx, getContactsCollection(db), login, contactDtoToDB(contact), contactID(id)); err != nil {
				return errors.Wrap(err, "update contact")
			}

			if err := createEvent(ctx, getNotificationsCollection(db), contactID(id), login, ActionCodeContactUpdated); err != nil {
				return errors.Wrap(err, "create event")
			}

			return nil
		})
	})
}

func (a *Adapter) DeleteContact(
	ctx context.Context,
	login string,
	id types.ContactID,
) error {
	err := tracing.SpanWrap(ctx, "mongodb.DeleteContact", func(ctx context.Context) error {
		tracing.AddEventToSpan(
			ctx,
			"contact delete",
			map[string]interface{}{
				"contact.login": login,
				"contact.id":    id,
			},
		)

		return mongodb.WithTx(ctx, a.db, func(ctx context.Context, db *mongodb.DB) error {
			if err := deleteContact(ctx, getContactsCollection(db), login, contactID(id)); err != nil {
				return errors.Wrap(err, "delete contact")
			}

			if err := createEvent(ctx, getNotificationsCollection(db), contactID(id), login, ActionCodeContactDeleted); err != nil {
				return errors.Wrap(err, "create event")
			}

			return nil
		})
	})

	if errors.Is(err, errors.ErrNotFound) {
		return nil
	}

	return err
}

func (a *Adapter) GetContact(
	ctx context.Context,
	login string,
	id types.ContactID,
) (contact *types.Contact, err error) {
	err = tracing.SpanWrap(ctx, "mongodb.GetContact", func(ctx context.Context) error {
		tracing.AddEventToSpan(
			ctx,
			"get contact",
			map[string]interface{}{
				"contact.login": login,
				"contact.id":    id,
			},
		)

		contactDB, err := getContact(ctx, getContactsCollection(a.db), login, contactID(id))
		if err != nil {
			return err
		}

		res := contactDbToDTO(*contactDB)
		contact = &res
		return nil
	})

	return
}

func (a *Adapter) GetAllContacts(
	ctx context.Context,
	login string,
) (contacts map[types.ContactID]types.Contact, err error) {
	err = tracing.SpanWrap(ctx, "mongodb.GetAllContacts", func(ctx context.Context) error {
		tracing.AddEventToSpan(
			ctx,
			"get all contacts",
			map[string]interface{}{"login": login},
		)

		contactsDB, err := getAllContacts(ctx, getContactsCollection(a.db), login)
		if err != nil {
			return err
		}

		contacts = make(map[types.ContactID]types.Contact, len(contactsDB))
		for id, contact := range contactsDB {
			contacts[types.ContactID(id)] = contactDbToDTO(contact)
		}

		return nil
	})

	return
}

func (a *Adapter) DeleteUserContacts(ctx context.Context, login string) error {
	err := tracing.SpanWrap(ctx, "mongodb.DeleteUserContacts", func(ctx context.Context) error {
		tracing.AddEventToSpan(ctx, "delete all contacts for user", map[string]interface{}{"login": login})
		// TODO addrbook: ? добавлять ли событие удаления всех контактов пользака (authenticator должен послать событие удаления пользака) ?
		return deleteAllContacts(ctx, getContactsCollection(a.db), login)
	})

	if errors.Is(err, errors.ErrNotFound) {
		err = nil
	}

	return err
}

func (a *Adapter) GetEvents(ctx context.Context, tsOffset time.Duration) (res []types.EventDTO, err error) {
	err = tracing.SpanWrap(ctx, "mongodb.GetEvents", func(ctx context.Context) error {
		collection := getNotificationsCollection(a.db)
		notifications, err := getEventsAndUpdateTs(ctx, collection, tsOffset)

		res = make([]types.EventDTO, len(notifications))
		for i, n := range notifications {
			if res[i], err = eventToDTO(n); err != nil {
				attrs := map[string]any{
					"event.action": n.Action,
					"event.id":     n.EventID,
					"event.login":  n.Login,
				}
				tracing.AddErrorToSpan(ctx, errors.Wrap(err, "convert notification to DTO"), attrs)
				res = nil
				return errors.Wrap(errors.ErrInternalError, "invalid event format")
			}
		}

		return err
	})

	return
}

func (a *Adapter) DeleteEvent(ctx context.Context, id types.EventID) error {
	return tracing.SpanWrap(ctx, "mongodb.DeleteEvents", func(ctx context.Context) error {
		return deleteEvent(ctx, getNotificationsCollection(a.db), eventID(id))
	})
}

func getContactsCollection(db *mongodb.DB) *mongodb.Collection {
	return db.Collection(contactsCollectionName)
}

func getNotificationsCollection(db *mongodb.DB) *mongodb.Collection {
	return db.Collection(notificationsCollectionName)
}

func eventToDTO(ev event) (types.EventDTO, error) {
	res := types.EventDTO{
		EventID:   types.EventID(ev.EventID),
		ContactID: types.ContactID(ev.ContactID),
		Login:     ev.Login,
		Ts:        ev.Ts,
	}

	err := res.Action.FromUint(ev.Action)
	return res, err
}

func contactDbToDTO(contact contact) types.Contact {
	dtoContact := types.Contact{
		FirstName:  contact.FirstName,
		LastName:   contact.LastName,
		MiddleName: contact.MiddleName,
		Address:    contact.Address,
	}

	dtoContact.Phones = make([]types.PhoneNumber, len(contact.PhoneNumbers))
	for i := range contact.PhoneNumbers {
		p := &contact.PhoneNumbers[i]
		dtoContact.Phones[i] = types.PhoneNumber{Tag: p.Tag, Number: p.Number}
	}

	return dtoContact
}

func contactDtoToDB(c types.Contact) contact {
	dbContact := contact{
		FirstName:  c.FirstName,
		LastName:   c.LastName,
		MiddleName: c.MiddleName,
		Address:    c.Address,
	}

	dbContact.PhoneNumbers = make([]phoneNumber, len(c.Phones))
	for i := range c.Phones {
		p := &c.Phones[i]
		dbContact.PhoneNumbers[i] = phoneNumber{Tag: p.Tag, Number: p.Number}
	}

	return dbContact
}

type (
	Adapter struct {
		db *mongodb.DB
	}
)

const (
	contactsCollectionName      = "contacts"
	notificationsCollectionName = "notifications"
)
