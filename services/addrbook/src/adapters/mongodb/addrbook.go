package mongodb

import (
	"addrbook/src/types"
	"context"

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
		newContactID := ContactID(toolsTypes.NewUUID())

		tracing.AddEventToSpan(
			ctx,
			"create contact",
			map[string]interface{}{
				"contact.login": login,
				"contact.id":    newContactID,
			},
		)

		if err := createContactAndAddEvent(ctx, a.getCollection(), login, contactDtoToDB(contact), newContactID); err != nil {
			return err
		}

		id = types.ContactID(newContactID)
		return nil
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

		return updateContactAndAddEvent(ctx, a.getCollection(), login, contactDtoToDB(contact), id)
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

		return deleteContactAndAddEvent(ctx, a.getCollection(), login, id)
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

		contactDB, err := getContact(ctx, a.getCollection(), login, id)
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

		contactsDB, err := getAllContacts(ctx, a.getCollection(), login)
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
		return deleteAllContacts(ctx, a.getCollection(), login)
	})

	if errors.Is(err, errors.ErrNotFound) {
		err = nil
	}

	return err
}

func (a *Adapter) HandleEvents(
	ctx context.Context,
	handler func(context.Context, *types.EventDTO) bool,
	limit uint64,
) error {
	return tracing.SpanWrap(ctx, "mongodb.HandleEvents", func(ctx context.Context) error {
		collection := a.getCollection()
		// Считывание событий из документов, откуда долго не считывали
		notifications, err := getEventsAndUpdateTs(ctx, collection, eventsTsOffset, limit)
		if err != nil {
			return err
		}

		// Обработка событий
		var (
			wg sync.WaitGroup
			m  sync.Mutex
		)
		producedEventIDs := make([]EventID, 0, len(notifications))

		for i := range notifications {
			wg.Add(1)
			go func(pos int) {
				defer wg.Done()

				curNotification := &notifications[pos]
				if handler(ctx, notificationToDTO(curNotification)) {
					m.Lock()
					defer m.Unlock()
					producedEventIDs = append(producedEventIDs, curNotification.ID)
				}
			}(i)
		}

		wg.Wait()

		// Удаляем обработанные события из БД
		err = deleteEvents(ctx, collection, producedEventIDs...)
		return errors.Wrap(err, "handled notifications remove")
	})
}

func (a *Adapter) getCollection() *mongodb.Collection {
	return a.db.Collection(contactsCollectionName)
}

// TODO addrbook: запилить методы

func contactDbToDTO(contact Contact) types.Contact {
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

func contactDtoToDB(contact types.Contact) Contact {
	dbContact := Contact{
		FirstName:  contact.FirstName,
		LastName:   contact.LastName,
		MiddleName: contact.MiddleName,
		Address:    contact.Address,
	}

	dbContact.PhoneNumbers = make([]PhoneNumber, len(contact.Phones))
	for i := range contact.Phones {
		p := &contact.Phones[i]
		dbContact.PhoneNumbers[i] = PhoneNumber{Tag: p.Tag, Number: p.Number}
	}

	return dbContact
}

type (
	Adapter struct {
		db *mongodb.DB
	}
)

const (
	contactsCollectionName = "contacts"

	eventsTsOffset = 3 * time.Second
)
