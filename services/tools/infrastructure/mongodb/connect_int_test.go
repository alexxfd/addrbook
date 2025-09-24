//go:build integration
// +build integration

package mongodb

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"time"

	"tools/errors"
	"tools/types"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"

	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConnect(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	r := require.New(t)
	db := connectToDb(ctx, t)
	defer func() {
		r.NoError(db.Client().Disconnect(ctx))
	}()

	collection := db.Collection("test")

	testVal := Test{ID: types.NewUUID(), S: "qwerty", I: -12345}
	res, err := collection.InsertOne(ctx, &testVal)
	r.NoError(err)
	id := bson.D{{"_id", testVal.ID}}
	r.Equal(bson.Binary{Data: testVal.ID[:]}, res.InsertedID)

	findRes := collection.FindOne(ctx, id)
	r.NoError(findRes.Err())

	var actual Test
	r.NoError(findRes.Decode(&actual))
	r.Equal(testVal, actual)

	testVal2 := Test{ID: testVal.ID, S: "Упячка", I: 98765}
	findRes = collection.FindOneAndReplace(ctx, id, &testVal2)
	r.NoError(findRes.Err())
	r.NoError(findRes.Decode(&actual))
	r.Equal(testVal, actual)

	findRes = collection.FindOne(ctx, id)
	r.NoError(findRes.Err())
	r.NoError(findRes.Decode(&actual))
	r.Equal(testVal2, actual)

	delRes, err := collection.DeleteOne(ctx, id)
	r.NoError(err)
	r.Equal(int64(1), delRes.DeletedCount)

	delRes, err = collection.DeleteOne(ctx, id)
	r.NoError(err)
	r.Equal(int64(0), delRes.DeletedCount)

	findRes = collection.FindOne(ctx, id)
	r.ErrorIs(ConvertError(findRes.Err()), errors.ErrNotFound)
}

func connectToDb(ctx context.Context, t *testing.T) *DB {
	const (
		intTestEnabled      = "INT_TEST_MONGO_ENABLED"
		hostEnvironment     = "INT_TEST_MONGO_HOST"
		portEnvironment     = "INT_TEST_MONGO_PORT"
		usernameEnvironment = "INT_TEST_MONGO_USERNAME"
		passwordEnvironment = "INT_TEST_MONGO_PASSWORD"
		dbNameEnvironment   = "INT_TEST_MONGO_DB_NAME"
	)

	if _, set := os.LookupEnv(intTestEnabled); !set {
		t.Skip("mongodb integration tests are disabled")
	}

	r := require.New(t)
	host, set := os.LookupEnv(hostEnvironment)
	r.True(set, fmt.Sprintf("variable %s must be set", hostEnvironment))

	port, err := strconv.ParseUint(os.Getenv(portEnvironment), 10, 16)
	r.NoError(err, os.Getenv(portEnvironment))

	dbName := "addrbook_test"
	if envVal, set := os.LookupEnv(dbNameEnvironment); set {
		dbName = envVal
	}

	var dbOpts []ConnectorOption
	if username, set := os.LookupEnv(usernameEnvironment); set {
		if password, set := os.LookupEnv(passwordEnvironment); set {
			dbOpts = append(dbOpts, WithAuthentication(username, password, dbName))
		}
	}

	db, err := Connect(host, uint16(port), dbName, dbOpts...)
	r.NoError(err, "connect to mongodb")
	r.NotNil(db)
	if !assert.NoError(t, db.Client().Ping(ctx, readpref.Primary())) {
		r.NoError(db.Client().Disconnect(ctx))
		r.True(false)
	}

	return db
}

type (
	Test struct {
		ID types.UUID `bson:"_id"`
		S  string     `bson:"str_val"`
		I  int64      `bson:"int_val"`
	}
)
