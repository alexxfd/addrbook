//go:build integration
// +build integration

package mongodb

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"sync"
	"time"

	"tools/errors"
	"tools/types"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readconcern"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
	"go.mongodb.org/mongo-driver/v2/mongo/writeconcern"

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
		r.Equal(bson.Binary{Data: testVal.ID[:]}, res.InsertedID)

		res, err = collection.InsertOne(ctx, &testVal)
		r.ErrorIs(ConvertError(err), errors.ErrAlreadyExists)

		id := KeyValueSlice{{"_id", testVal.ID}}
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

		update := KeyValueSlice{{"$set", KeyValueSlice{{"str_val", "ололо"}}}}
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

		testVal := TestExt{ID: "upyachka"}
		id := KeyValueSlice{{"_id", testVal.ID}}
		_, err := collection.DeleteOne(ctx, id)
		r.NoError(err)

		subitemID := types.NewUUID()
		val := TestInt{S: "ololo", I: -123, B: true}
		updateRes := collection.FindOneAndUpdate(
			ctx,
			id,
			KeyValueSlice{{"$set", Map{"values_map." + subitemID.String(): val}}},
			options.FindOneAndUpdate().SetUpsert(true),
		)
		r.ErrorIs(ConvertError(updateRes.Err()), errors.ErrNotFound)

		testVal.Values = map[types.UUID]TestInt{subitemID: val}

		findRes := collection.FindOne(ctx, id)
		r.NoError(findRes.Err())

		var updatedDocument TestExt
		r.NoError(findRes.Decode(&updatedDocument))
		r.Equal(testVal, updatedDocument)

		updateRes = collection.FindOneAndUpdate(
			ctx,
			id,
			KeyValueSlice{{"$unset", Map{"values_map." + subitemID.String(): 1}}},
		)
		r.NoError(updateRes.Err())
		r.NoError(updateRes.Decode(&updatedDocument))

		delete(testVal.Values, subitemID)
		findRes = collection.FindOne(ctx, id)
		r.NoError(findRes.Err())
		var updatedDocument2 TestExt
		r.NoError(findRes.Decode(&updatedDocument2))
		r.Equal(testVal, updatedDocument2)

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

		tsNow := time.Now().Round(time.Millisecond)

		ids := []types.UUID{
			types.NewUUID(),
			types.NewUUID(),
			types.NewUUID(),
		}

		testValues := []TestExt{
			{
				ID: "ololo",
				Values: map[types.UUID]TestInt{
					ids[0]: {S: "qaz", I: -123, B: true},
					ids[1]: {S: "qwerty", I: 456, B: false},
				},
				Ts: tsNow,
			},
			{
				ID: "upyachka",
				Values: map[types.UUID]TestInt{
					ids[2]: {},
				},
			},
			{
				ID: "ololo2",
				Values: map[types.UUID]TestInt{
					ids[0]: {S: "qaz", I: -123, B: true},
					ids[1]: {S: "qwerty", I: 456, B: false},
				},
			},
		}

		_, err := collection.DeleteMany(ctx, KeyValueSlice{})
		r.NoError(err)

		for _, val := range testValues {
			_, err = collection.InsertOne(ctx, &val)
			r.NoError(err)
		}

		findFilter := KeyValueSlice{{"ts", Map{"$lt": tsNow}}}
		cursor, err := collection.Find(ctx, findFilter)
		r.NoError(err)

		var docs []TestExt
		r.NoError(cursor.All(ctx, &docs))
		r.Equal([]TestExt{testValues[1], testValues[2]}, docs)

		updateFilter := Map{"ts": Map{"$lt": tsNow}}
		update := KeyValueSlice{
			{"$set", Map{"ts": tsNow.Add(time.Second)}},
		}
		updateRes, err := collection.UpdateMany(ctx, updateFilter, update)
		r.NoError(err)
		r.NotNil(updateRes)

		testValues[1].Ts = tsNow.Add(time.Second)
		testValues[2].Ts = tsNow.Add(time.Second)

		cursor, err = collection.Find(ctx, KeyValueSlice{})
		r.NoError(err)

		docs = nil
		r.NoError(cursor.All(ctx, &docs))

		r.Equal(len(testValues), len(docs))
		for i := range testValues {
			r.Equal(testValues[i].Ts.Nanosecond(), docs[i].Ts.Nanosecond(), 0)
			docs[i].Ts = testValues[i].Ts
		}
		r.Equal(testValues, docs)

		cursor, err = collection.Find(ctx, KeyValueSlice{}, FindOpts().SetProjection(Map{"ts": 1}))
		r.NoError(err)

		docs = nil
		r.NoError(cursor.All(ctx, &docs))

		testValues2 := append([]TestExt{}, testValues...)
		r.Equal(len(testValues2), len(docs))
		for i := range testValues2 {
			testValues2[i].Values = nil
			r.Equal(testValues2[i].Ts.Nanosecond(), docs[i].Ts.Nanosecond(), 0)
			docs[i].Ts = testValues2[i].Ts
		}
		r.Equal(testValues2, docs)
	})

	t.Run("test transactions", func(t *testing.T) {
		r := require.New(t)

		client := collection.Database().Client()
		txnOpts := options.Transaction().SetReadConcern(readconcern.Majority()).SetWriteConcern(writeconcern.Majority()).SetReadPreference(readpref.Primary())
		opts := options.Session().SetDefaultTransactionOptions(txnOpts).SetCausalConsistency(true)
		sess, err := client.StartSession(opts)
		r.NoError(err)
		defer sess.EndSession(ctx)

		databaseName := collection.Database().Name()
		collectionName := collection.Name()

		t.Run("abort", func(t *testing.T) {
			r := require.New(t)
			testVal := Test{ID: types.NewUUID(), S: "qwerty", I: -12345}

			err := mongo.WithSession(
				ctx,
				sess,
				func(ctx context.Context) error {
					sess := mongo.SessionFromContext(ctx)
					r.NoError(sess.StartTransaction())

					collection := sess.Client().Database(databaseName).Collection(collectionName)

					res, err := collection.InsertOne(ctx, &testVal)
					r.NoError(err)
					r.Equal(bson.Binary{Data: testVal.ID[:]}, res.InsertedID)

					findRes := collection.FindOne(ctx, KeyValueSlice{{"_id", testVal.ID}})
					r.NoError(findRes.Err())

					var doc Test
					r.NoError(findRes.Decode(&doc))
					r.Equal(testVal, doc)

					r.NoError(sess.AbortTransaction(ctx))
					return nil
				},
			)

			r.NoError(err)
			findRes := collection.FindOne(ctx, KeyValueSlice{{"_id", testVal.ID}})
			r.ErrorIs(ConvertError(findRes.Err()), errors.ErrNotFound)
		})

		t.Run("commit", func(t *testing.T) {
			r := require.New(t)
			testVal := Test{ID: types.NewUUID(), S: "qwerty", I: -12345}

			err := mongo.WithSession(
				ctx,
				sess,
				func(ctx context.Context) error {
					sess := mongo.SessionFromContext(ctx)
					r.NoError(sess.StartTransaction())

					collection := sess.Client().Database(databaseName).Collection(collectionName)

					res, err := collection.InsertOne(ctx, &testVal)
					r.NoError(err)
					r.Equal(bson.Binary{Data: testVal.ID[:]}, res.InsertedID)

					findRes := collection.FindOne(ctx, KeyValueSlice{{"_id", testVal.ID}})
					r.NoError(findRes.Err())

					var doc Test
					r.NoError(findRes.Decode(&doc))
					r.Equal(testVal, doc)

					r.NoError(sess.CommitTransaction(ctx))

					return nil
				},
			)

			r.NoError(err)
			findRes := collection.FindOne(ctx, KeyValueSlice{{"_id", testVal.ID}})
			r.NoError(findRes.Err())

			var doc Test
			r.NoError(findRes.Decode(&doc))
			r.Equal(testVal, doc)

			_, err = collection.DeleteOne(ctx, KeyValueSlice{{"_id", testVal.ID}})
			r.NoError(err)
		})

		t.Run("concurrent", func(t *testing.T) {
			r := require.New(t)

			var void struct{}
			chPingPong := make(chan struct{})
			testVal := Test{ID: types.NewUUID(), S: "qwerty", I: -12345}

			go func(ctx context.Context) {
				defer close(chPingPong)

				sess := mongo.SessionFromContext(ctx)
				r.NoError(sess.StartTransaction())

				collection := sess.Client().Database(databaseName).Collection(collectionName)

				res, err := collection.InsertOne(ctx, &testVal)
				r.NoError(err)
				r.Equal(bson.Binary{Data: testVal.ID[:]}, res.InsertedID)

				findRes := collection.FindOne(ctx, KeyValueSlice{{"_id", testVal.ID}})
				r.NoError(findRes.Err())

				chPingPong <- void
				<-chPingPong
				r.NoError(sess.CommitTransaction(ctx))
			}(mongo.NewSessionContext(ctx, sess))

			<-chPingPong
			findRes := collection.FindOne(ctx, KeyValueSlice{{"_id", testVal.ID}})
			r.ErrorIs(ConvertError(findRes.Err()), errors.ErrNotFound)

			chPingPong <- void
			<-chPingPong
			findRes = collection.FindOne(ctx, KeyValueSlice{{"_id", testVal.ID}})
			r.NoError(findRes.Err())

			var doc Test
			r.NoError(findRes.Decode(&doc))
			r.Equal(testVal, doc)

			_, err = collection.DeleteOne(ctx, KeyValueSlice{{"_id", testVal.ID}})
			r.NoError(err)
		})

		t.Run("concurrent2", func(t *testing.T) {
			r := require.New(t)

			chPingPong := make(chan struct{})
			testVal := Test{ID: types.NewUUID(), S: "qwerty", I: -12345}

			insertRes, err := collection.InsertOne(ctx, &testVal)
			r.NoError(err)
			r.Equal(bson.Binary{Data: testVal.ID[:]}, insertRes.InsertedID)

			id := FieldID[types.UUID]{ID: testVal.ID}

			var (
				void struct{}
				wg   sync.WaitGroup
			)

			wg.Add(1)
			go func(ctx context.Context) {
				defer wg.Done()

				errTx := errors.New("tx test error")
				err := WithTx(
					ctx,
					db,
					func(ctx context.Context, db *DB) error {
						ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
						defer cancel()

						collection := db.Collection(collectionName)

						findRes := collection.FindOne(ctx, id)
						r.NoError(findRes.Err())

						var doc Test
						r.NoError(findRes.Decode(&doc))
						r.Equal(testVal, doc)

						chPingPong <- void
						<-chPingPong

						findRes2 := collection.FindOne(ctx, id)
						r.NoError(findRes2.Err())

						var doc2 Test
						r.NoError(findRes2.Decode(&doc2))
						r.Equal(testVal, doc2)

						chPingPong <- void

						findRes3 := collection.FindOne(ctx, id)
						r.NoError(findRes3.Err())

						var doc3 Test
						r.NoError(findRes3.Decode(&doc3))
						r.Equal(testVal, doc3)

						return errTx
					},
				)
				r.Equal(errTx, err)
			}(ctx)

			wg.Add(1)
			go func(ctx context.Context) {
				defer wg.Done()

				ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
				defer cancel()

				err := WithTx(
					ctx,
					db,
					func(ctx context.Context, db *DB) error {
						collection := db.Collection(collectionName)

						<-chPingPong

						expectVal := testVal
						expectVal.S = "ololo"

						updateRes := collection.FindOneAndUpdate(
							ctx,
							id,
							KeyValueSlice{{"$set", Map{"str_val": expectVal.S}}},
						)
						r.NoError(updateRes.Err())

						findRes := collection.FindOne(ctx, id)
						r.NoError(findRes.Err())

						var doc Test
						r.NoError(findRes.Decode(&doc))
						r.Equal(expectVal, doc)

						chPingPong <- void

						return nil
					},
				)
				<-chPingPong
				r.NoError(err)
			}(ctx)

			wg.Wait()

			findRes := collection.FindOne(ctx, KeyValueSlice{{"_id", testVal.ID}})
			r.NoError(findRes.Err())

			var doc Test
			testVal.S = "ololo"
			r.NoError(findRes.Decode(&doc))
			r.Equal(testVal, doc)

			_, err = collection.DeleteOne(ctx, KeyValueSlice{{"_id", testVal.ID}})
			r.NoError(err)
		})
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

	dbOpts = append(dbOpts, WithReplicaSet("rs0"), WithDirect(true))

	db, err := Connect([]string{fmt.Sprintf("%s:%d", host, port)}, dbName, dbOpts...)
	r.NoError(err, "connect to mongodb")
	r.NotNil(db)
	if !assert.NoError(t, db.Client().Ping(ctx, readpref.Primary())) {
		r.NoError(db.Client().Disconnect(ctx))
		t.Fatal()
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
