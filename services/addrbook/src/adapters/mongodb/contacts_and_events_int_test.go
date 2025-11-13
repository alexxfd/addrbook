//go:build integration
// +build integration

package mongodb

import (
	"context"
	"time"

	"testing"

	"github.com/stretchr/testify/require"
)

func Test_contactsCRUD(t *testing.T) {
	const collectionName = "addrbook_test"

	var success bool

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	r := require.New(t)

	db := connectToDb(ctx, t)
	defer func() {
		require.NoError(t, db.Client().Disconnect(ctx))
	}()

	collection := db.Collection(collectionName)

	t.Run("test contacts create", func(t *testing.T) {
	})
	r.True(success, "test contacts create")
	success = false

	t.Run("test contacts update", func(t *testing.T) {
	})
	r.True(success, "test contacts update")
	success = false

	t.Run("test contacts delete", func(t *testing.T) {
	})
	r.True(success, "test contacts delete")
	success = false

	t.Run("test events", func(t *testing.T) {
	})
	r.True(success, "test events")
}

func connectToDb(ctx context.Context, t *testing.T) *DB {
	const (
		intTestEnabled      = "INT_TEST_ADDRBOOK_ENABLED"
		hostEnvironment     = "INT_TEST_ADDRBOOK_HOST"
		portEnvironment     = "INT_TEST_ADDRBOOK_PORT"
		usernameEnvironment = "INT_TEST_ADDRBOOK_USERNAME"
		passwordEnvironment = "INT_TEST_ADDRBOOK_PASSWORD"
		dbNameEnvironment   = "INT_TEST_ADDRBOOK_DB_NAME"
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
