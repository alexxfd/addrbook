package mongodb

import (
	"context"
	"time"

	"tools/errors"
	"tools/infrastructure/mongodb"
	"tools/types"
)

func createContactAndAddEvent(
	ctx context.Context,
	collection *mongodb.Collection,
	login string,
	contact Contact,
	contactID ContactID,
) error {
	ev := Event{
		Login:     login,
		EventID:   EventID(types.NewUUID()),
		ContactID: contactID,
		Action:    ActionCodeContactCreated,
		Ts:        time.Now(),
	}

	updateRes := collection.FindOneAndUpdate(
		ctx,
		mongodb.FieldID[string]{login},
		mongodb.KeyValueSlice{
			mongodb.MakeUpdateSetAction(
				map[string]any{
					"contacts." + contactID.String(): contact,
					"events." + ev.EventID.String():  ev,
				},
			),
		},
		mongodb.FindOneAndUpdateOpts().SetUpsert(true),
	)

	if err := mongodb.ConvertError(updateRes.Err()); err != nil && !errors.Is(err, errors.ErrNotFound) {
		return err
	}

	return nil
}

func updateContactAndAddEvent(
	ctx context.Context,
	collection *mongodb.Collection,
	login string,
	contact Contact,
	contactID ContactID,
) error {
	ev := Event{
		Login:     login,
		EventID:   EventID(types.NewUUID()),
		ContactID: contactID,
		Action:    ActionCodeContactUpdated,
		Ts:        time.Now(),
	}

	contactTag := "contacts." + contactID.String()
	filter := mongodb.Map{
		mongodb.TagID: login,
		contactTag:    mongodb.MakeExistCondition(true),
	}

	updateRes := collection.FindOneAndUpdate(
		ctx,
		filter,
		mongodb.KeyValueSlice{
			mongodb.MakeUpdateSetAction(
				map[string]any{
					contactTag:                      contact,
					"events." + ev.EventID.String(): ev,
				},
			),
		},
	)

	return mongodb.ConvertError(updateRes.Err())
}

func deleteContactAndAddEvent(
	ctx context.Context,
	collection *mongodb.Collection,
	login string,
	contactID ContactID,
) error {
	ev := Event{
		Login:     login,
		EventID:   EventID(types.NewUUID()),
		ContactID: contactID,
		Action:    ActionCodeContactDeleted,
		Ts:        time.Now(),
	}

	contactTag := "contacts." + contactID.String()
	filter := mongodb.Map{
		mongodb.TagID: login,
		contactTag:    mongodb.MakeExistCondition(true),
	}
	updateRes := collection.FindOneAndUpdate(
		ctx,
		filter,
		mongodb.KeyValueSlice{
			mongodb.MakeUpdateUnsetAction(contactTag),
			mongodb.MakeUpdateSetAction(map[string]any{"events." + ev.EventID.String(): ev}),
		},
	)

	return mongodb.ConvertError(updateRes.Err())
}

func deleteAllContacts(
	ctx context.Context,
	collection *mongodb.Collection,
	login string,
) error {
	switch delRes, err := collection.DeleteOne(ctx, mongodb.FieldID[string]{login}); {
	case err != nil:
		return mongodb.ConvertError(err)
	case delRes.DeletedCount == 0:
		return errors.ErrNotFound
	}

	return nil
}

func getContact(
	ctx context.Context,
	collection *mongodb.Collection,
	login string,
	contactID ContactID,
) (*Contact, error) {
	findRes := collection.FindOne(
		ctx,
		mongodb.FieldID[string]{login},
		options.FindOne().SetProjection(mongodb.Map{"contacts." + contactID.String(): 1}),
	)

	if err := findRes.Err(); err != nil {
		return nil, errors.Wrap(mongodb.ConvertError(err), "get user record")
	}

	var user UserContacts
	if err := findRes.Decode(&user); err != nil {
		return nil, errors.Wrap(mongodb.ConvertError(err), "user record decode")
	}

	res, ok := user.Contacts[contactID]
	if !ok {
		return nil, errors.Wrap(errors.ErrNotFound, "contact")
	}

	return &res, nil
}

func getAllContacts(
	ctx context.Context,
	collection *mongodb.Collection,
	login string,
) (map[ContactID]Contact, error) {
	findRes := collection.FindOne(ctx, mongodb.FieldID[string]{login})
	if err := findRes.Err(); err != nil {
		return nil, errors.Wrap(mongodb.ConvertError(err), "get user record")
	}

	var user UserContacts
	if err := findRes.Decode(&user); err != nil {
		return nil, errors.Wrap(mongodb.ConvertError(err), "user record decode")
	}
	return user.Contacts, nil
}
