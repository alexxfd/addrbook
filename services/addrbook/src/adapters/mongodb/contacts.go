package mongodb

import (
	"context"

	"addrbook/src/types"

	"tools/errors"
	"tools/infrastructure/mongodb"

	"go.mongodb.org/mongo-driver/v2/mongo"
)

func createContact(ctx context.Context, coll *mongo.Collection, login string, contact Contact) (ContactID, error) {
	contactID := ContactID(types.NewUUID())
	updateRes := collection.FindOneAndUpdate(
		ctx,
		mongodb.FieldID[string]{login},
		bson.D{
			{"$set", bson.M{"contacts." + contactID.String(): contact}},
		},
		options.FindOneAndUpdate().SetUpsert(true),
	)

	if err := ConvertError(updateRes.Err()); err != nil && !errors.Is(err, errors.ErrNotFound) {
		return ContactID{}, err
	}

	return contactID, nil
}
