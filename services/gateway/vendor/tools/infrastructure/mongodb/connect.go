package mongodb

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func Connect(
	host string,
	port uint16,
	dbName string,
	opts ...ConnectorOption,
) (*DB, error) {
	// TODO addrbook: заиспользовать ClientOptions-ы (в т.ч., для указания хостов)
	cfg := options.Client().ApplyURI(fmt.Sprintf("mongodb://%s:%d", host, port))
	for _, opt := range opts {
		opt(cfg)
	}

	client, err := mongo.Connect(cfg)
	if err != nil {
		return nil, err
	}

	return &DB{
		Database:  client.Database(dbName),
		closeFunc: func() error { return client.Disconnect(context.Background()) },
	}, nil
}

func (d *DB) Close() error {
	if d.closeFunc != nil {
		return d.closeFunc()
	}

	return nil
}

func (d *DB) GetNative() *mongo.Database {
	return d.Database
}

type (
	DB struct {
		*mongo.Database
		closeFunc func() error
	}

	// FieldID[T any] struct {
	// 	ID T `bson:"_id"`
	// }
)

const (
	TagID = "_id"
)
