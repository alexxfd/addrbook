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
	// TODO addrbook: проверить миграции (запилить отдельно)
	// t.Fatal("TODO addrbook: implement")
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
