//go:build integration
// +build integration

package scylladb

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"time"

	"tools/infrastructure/scylladb/migrate"
	"tools/infrastructure/utils"

	"testing"

	"github.com/stretchr/testify/require"
)

func TestConnect(t *testing.T) {
	const (
		migrationsDir = "test_data"
	)

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	db := connectToDb(ctx, t)

	r := require.New(t)
	cfgLock := &migrate.MigrationLockConfig{LocksTableName: "tests_locker", LockName: "test_lock"}
	r.NoError(migrate.MigrateBySession(ctx, db.Session, migrationsDir, cfgLock))

	t.Run("test queries", func(t *testing.T) {
		testQueries(t, ctx, db)
	})
}

func testQueries(t *testing.T, ctx context.Context, db *Session) {
	r := require.New(t)
	r.NotNil(db)

	session := db.Session
	r.NotNil(session)

	testValues := []testTable1{
		{PartID: 12345, ID: 54321, ValText: "example1"},
		{PartID: 12345, ID: 55555, ValText: "example2"},
		{PartID: 12345, ID: 77777, ValText: "example3"},
		{PartID: 54321, ID: 11111, ValText: "example4"},
		{PartID: 54321, ID: 22222, ValText: "example5"},
	}

	for i, val := range testValues {
		argsMap, success := utils.GetArgsMap(&val)
		r.True(success, i)

		namesStr, insertParams := utils.GetNamesAndValuesFromArgsMap(argsMap)

		query := session.Query(
			fmt.Sprintf("INSERT INTO %s (%s) VALUES(%s)", testTable1Name, namesStr, GetPlaceholdersString(len(insertParams))),
			insertParams...,
		).WithContext(ctx)

		err := query.Exec()
		query.Release()
		r.NoError(err, i)
	}

	querySelect := session.Query(fmt.Sprintf("SELECT * FROM %s", testTable1Name)).WithContext(ctx)

	actualValues, err := HandleQueryResultWithScan[testTable1](querySelect.Iter())
	r.NoError(err)
	r.Equal(testValues, actualValues)

	r.NoError(session.Query(fmt.Sprintf("TRUNCATE TABLE %s", testTable1Name)).WithContext(ctx).Exec())

	actualValues, err = HandleQueryResultWithScan[testTable1](querySelect.Iter())
	r.NoError(err)
	r.Empty(actualValues)
}

func connectToDb(ctx context.Context, t *testing.T) *Session {
	const (
		intTestEnabled      = "INT_TEST_SCYLLA_ENABLED"
		hostEnvironment     = "INT_TEST_SCYLLA_HOST"
		portEnvironment     = "INT_TEST_SCYLLA_PORT"
		usernameEnvironment = "INT_TEST_SCYLLA_USERNAME"
		passwordEnvironment = "INT_TEST_SCYLLA_PASSWORD"
		keyspaceEnvironment = "INT_TEST_SCYLLA_KEYSPACE_NAME"
	)

	if _, set := os.LookupEnv(intTestEnabled); !set {
		t.Skip("scylladb integration tests are disabled")
	}

	r := require.New(t)
	host, set := os.LookupEnv(hostEnvironment)
	r.True(set, fmt.Sprintf("variable %s must be set", hostEnvironment))

	var dbOpts []ConnectorOption
	if portStr, set := os.LookupEnv(portEnvironment); set {
		port, err := strconv.ParseUint(portStr, 10, 16)
		r.NoError(err, "parse port number")
		dbOpts = append(dbOpts, WithPort(uint16(port)))
	}
	if keyspace, set := os.LookupEnv(keyspaceEnvironment); set {
		dbOpts = append(dbOpts, WithKeyspace(keyspace))
	}
	if username, set := os.LookupEnv(usernameEnvironment); set {
		if password, set := os.LookupEnv(passwordEnvironment); set {
			dbOpts = append(dbOpts, WithAuthentication(username, password))
		}
	}

	db, err := Connect([]string{host}, dbOpts...)
	r.NoError(err, "connect to scylladb")
	r.NotNil(db)
	r.NoError(db.Ping(ctx))
	return db
}

type (
	testTable1 struct {
		PartID  uint64 `db:"part_id"`
		ID      uint64 `db:"id"`
		ValText string `db:"val_text"`
	}
)

const (
	testTable1Name = "test_table1"
)
