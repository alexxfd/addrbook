package mongodb

import (
	"context"

	"tools/errors"
	"tools/infrastructure/mongodb"

	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func createContact(
	ctx context.Context,
	collection *mongodb.Collection,
	login string,
	contact contact,
	contactID contactID,
) error {
	updateRes := collection.FindOneAndUpdate(
		ctx,
		mongodb.FieldID[string]{login},
		mongodb.KeyValueSlice{
			mongodb.MakeUpdateSetAction(
				map[string]any{
					"contacts." + contactID.String(): contact,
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

func updateContact(
	ctx context.Context,
	collection *mongodb.Collection,
	login string,
	contact contact,
	contactID contactID,
) error {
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
				map[string]any{contactTag: contact},
			),
		},
	)

	return mongodb.ConvertError(updateRes.Err())
}

func deleteContact(
	ctx context.Context,
	collection *mongodb.Collection,
	login string,
	contactID contactID,
) error {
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
	contactID contactID,
) (*contact, error) {
	findRes := collection.FindOne(
		ctx,
		mongodb.FieldID[string]{login},
		options.FindOne().SetProjection(mongodb.Map{"contacts." + contactID.String(): 1}),
	)

	if err := findRes.Err(); err != nil {
		return nil, errors.Wrap(mongodb.ConvertError(err), "get user record")
	}

	var user userContacts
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
) (map[contactID]contact, error) {
	findRes := collection.FindOne(ctx, mongodb.FieldID[string]{login})
	if err := findRes.Err(); err != nil {
		return nil, errors.Wrap(mongodb.ConvertError(err), "get user record")
	}

	var user userContacts
	if err := findRes.Decode(&user); err != nil {
		return nil, errors.Wrap(mongodb.ConvertError(err), "user record decode")
	}
	return user.Contacts, nil
}
