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
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"

	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConnect(t *testing.T) {
	const collectionName = "test"

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	db := connectToDb(ctx, t)
	defer func() {
		require.NoError(t, db.Client().Disconnect(ctx))
	}()

	collection := db.Collection(collectionName)

	t.Run("test insert-replace-delete", func(t *testing.T) {
		r := require.New(t)
		testVal := Test{ID: types.NewUUID(), S: "qwerty", I: -12345}
		res, err := collection.InsertOne(ctx, &testVal)
		r.NoError(err)
		id := bson.D{{"_id", testVal.ID}}
		r.Equal(bson.Binary{Data: testVal.ID[:]}, res.InsertedID)

		res, err = collection.InsertOne(ctx, &testVal)
		r.ErrorIs(ConvertError(err), errors.ErrAlreadyExists)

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

		update := bson.D{{"$set", bson.D{{"str_val", "ололо"}}}}
		findRes = collection.FindOneAndUpdate(ctx, id, update)
		r.NoError(findRes.Err())
		r.NoError(findRes.Decode(&actual))
		r.Equal(testVal2, actual)

		testVal2.S = "ололо"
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
	})

	t.Run("test subdocument CRUD", func(t *testing.T) {
		r := require.New(t)

		testVal1 := TestExt{ID: "upyachka", Values: make(map[types.UUID]TestInt)}
		res, err := collection.InsertOne(ctx, &testVal1)
		r.NoError(err)
		r.Equal(testVal1.ID, res.InsertedID)

		id := bson.D{{"_id", testVal1.ID}}

		subitemID := types.NewUUID()
		val := TestInt{S: "ololo", I: -123, B: true}
		updateRes := collection.FindOneAndUpdate(
			ctx,
			id,
			bson.D{{"$set", bson.M{"values_map." + subitemID.String(): val}}},
			options.FindOneAndUpdate().SetUpsert(true),
		)
		r.NoError(updateRes.Err())

		var updatedDocument TestExt
		r.NoError(updateRes.Decode(&updatedDocument))

		r.Equal(testVal1, updatedDocument)
		testVal1.Values[subitemID] = val

		findRes := collection.FindOne(ctx, id)
		r.NoError(findRes.Err())
		r.NoError(findRes.Decode(&updatedDocument))
		r.Equal(testVal1, updatedDocument)

		updateRes = collection.FindOneAndUpdate(
			ctx,
			id,
			bson.D{{"$unset", bson.M{"values_map." + subitemID.String(): 1}}},
		)
		r.NoError(updateRes.Err())
		r.NoError(updateRes.Decode(&updatedDocument))

		delete(testVal1.Values, subitemID)
		findRes = collection.FindOne(ctx, id)
		r.NoError(findRes.Err())
		var updatedDocument2 TestExt
		r.NoError(findRes.Decode(&updatedDocument2))
		r.Equal(testVal1, updatedDocument2)

		delRes, err := collection.DeleteOne(ctx, id)
		r.NoError(err)
		r.Equal(int64(1), delRes.DeletedCount)

		delRes, err = collection.DeleteOne(ctx, id)
		r.NoError(err)
		r.Equal(int64(0), delRes.DeletedCount)

		findRes = collection.FindOne(ctx, id)
		r.ErrorIs(ConvertError(findRes.Err()), errors.ErrNotFound)
	})

	t.Run("test filter and update", func(t *testing.T) {
		r := require.New(t)

		testVal1 := TestExt{ID: "ololo", Values: make(map[types.UUID]TestInt)}
		id1 := bson.D{{"_id", testVal1.ID}}
		_, err := collection.DeleteOne(ctx, id1)
		r.NoError(err)

		res, err := collection.InsertOne(ctx, &testVal1)
		r.NoError(err)
		r.Equal(testVal1.ID, res.InsertedID)

		tsNow := time.Now()
		opts := options.Find().SetSort(bson.M{"ts": 1})
		filter := bson.D{{"ts", bson.M{"$lt": tsNow}}}
		cursor, err := collection.Find(ctx, filter, opts)
		r.NoError(err)

		var results []TestExt
		r.NoError(cursor.All(ctx, &results))
		r.Equal([]TestExt{testVal1}, results)

		/*
			opts := options.Find().SetSort(bson.D{{"age", 1}})
			cursor, err := coll.Find(context.TODO(), bson.D{{"name", "Bob"}}, opts)
			if err != nil {
				log.Panic(err)
			}

			var results []bson.M
			if err = cursor.All(context.TODO(), &results); err != nil {
				log.Panic(err)
			}

			// Increment the age for all users whose birthday is today.
			today := time.Now().Format("01-01-1970")
			filter := bson.D{{"birthday", today}}
			update := bson.D{{"$inc", bson.D{{"age", 1}}}}

			result, err := coll.UpdateMany(context.TODO(), filter, update)
			if err != nil {
				log.Panic(err)
			}

			if result.MatchedCount != 0 {
				fmt.Println("matched and replaced an existing document")
				return
			}
		*/
		t.Fatal("TODO addrbook: test UpdateMany")
	})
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

	db, err := Connect([]string{fmt.Sprintf("%s:%d", host, port)}, dbName, dbOpts...)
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

		S string `bson:"str_val"`
		I int64  `bson:"int_val"`
	}

	TestExt struct {
		ID string `bson:"_id"`

		Values map[types.UUID]TestInt `bson:"values_map"`

		Ts time.Time `bson:"ts"`
	}

	TestInt struct {
		S string `bson:"str_val"`
		I int64  `bson:"int_val"`
		B bool   `bson:"bool_val"`
	}
)
