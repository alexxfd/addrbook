//go:build integration
// +build integration

package scylladb

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"time"

	"eventslog/src/types"

	"tools/infrastructure/scylladb"
	"tools/infrastructure/scylladb/migrate"
	toolsTypes "tools/types"

	"testing"

	"github.com/stretchr/testify/require"
)

func TestAdapter(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	session := connect(ctx, t)
	defer session.Close()

	runMigrations(ctx, t)

	t.Run("test write/read events", func(t *testing.T) {
		const (
			testLogin = "user1"
		)

		var (
			tsNow = time.Now().UTC().Round(time.Second)

			events = []types.EventDTO{
				{
					UserLogin: "some_user1",
					Ts:        tsNow.Add(-10 * time.Second),
					EventID:   toolsTypes.NewUUID(),
					Action:    types.ActionUserCreated,
				},
				{
					UserLogin: testLogin,
					Ts:        tsNow.Add(-5 * time.Second),
					EventID:   toolsTypes.NewUUID(),
					Action:    types.ActionUserCreated,
				},
				{
					UserLogin: testLogin,
					Ts:        tsNow.Add(-4 * time.Second),
					EventID:   toolsTypes.NewUUID(),
					Action:    types.ActionUserLogin,
				},
				{
					UserLogin: "some_user2",
					Ts:        tsNow.Add(-time.Second),
					EventID:   toolsTypes.NewUUID(),
					ContactID: toolsTypes.NewUUID(),
					Action:    types.ActionContactCreated,
				},
				{
					UserLogin: "some_user3",
					Ts:        tsNow.Add(-time.Second),
					EventID:   toolsTypes.NewUUID(),
					ContactID: toolsTypes.NewUUID(),
					Action:    types.ActionContactUpdated,
				},
				{
					UserLogin: testLogin,
					Ts:        tsNow.Add(-3 * time.Second),
					EventID:   toolsTypes.NewUUID(),
					ContactID: toolsTypes.NewUUID(),
					Action:    types.ActionContactCreated,
				},
				{
					UserLogin: "some_user4",
					Ts:        tsNow.Add(-2 * time.Second),
					EventID:   toolsTypes.NewUUID(),
					ContactID: toolsTypes.NewUUID(),
					Action:    types.ActionContactUpdated,
				},
				{
					UserLogin: testLogin,
					Ts:        tsNow.Add(-2 * time.Second),
					EventID:   toolsTypes.NewUUID(),
					ContactID: toolsTypes.NewUUID(),
					Action:    types.ActionContactUpdated,
				},
				{
					UserLogin: testLogin,
					Ts:        tsNow.Add(-1 * time.Second),
					EventID:   toolsTypes.NewUUID(),
					ContactID: toolsTypes.NewUUID(),
					Action:    types.ActionContactDeleted,
				},
				{
					UserLogin: testLogin,
					Ts:        tsNow.Add(3 * time.Second),
					EventID:   toolsTypes.NewUUID(),
					Action:    types.ActionUserDeleted,
				},
			}

			expectEvents = []types.EventDTO{events[1], events[2], events[5], events[7], events[8], events[9]}

			adp = New(session)
		)

		r := require.New(t)

		r.NoError(session.Query("TRUNCATE TABLE events").WithContext(ctx).Exec())

		for i, ev := range events {
			r.NoError(adp.StoreEvent(ctx, &ev), i)
		}

		actualEvents, err := adp.GetEventsLog(ctx, testLogin, nil, 0)
		r.NoError(err)
		r.Equal(expectEvents, actualEvents)

		actualEvents, err = adp.GetEventsLog(ctx, testLogin, &expectEvents[1].Ts, 0)
		r.NoError(err)
		r.Equal(expectEvents[1:], actualEvents)

		actualEvents, err = adp.GetEventsLog(ctx, testLogin, nil, 2)
		r.NoError(err)
		r.Equal(expectEvents[0:2], actualEvents)

		actualEvents, err = adp.GetEventsLog(ctx, testLogin, &expectEvents[1].Ts, 2)
		r.NoError(err)
		r.Equal(expectEvents[1:3], actualEvents)
	})
}

func runMigrations(ctx context.Context, t *testing.T) {
	const (
		intTestEnabled      = "INT_TEST_EVENTSLOG_SCYLLA_ENABLED"
		hostEnvironment     = "INT_TEST_EVENTSLOG_SCYLLA_HOST"
		portEnvironment     = "INT_TEST_EVENTSLOG_SCYLLA_PORT"
		usernameEnvironment = "INT_TEST_EVENTSLOG_SCYLLA_MIGRATOR_USERNAME"
		passwordEnvironment = "INT_TEST_EVENTSLOG_SCYLLA_MIGRATOR_PASSWORD"
		keyspaceEnvironment = "INT_TEST_EVENTSLOG_SCYLLA_KEYSPACE_NAME"

		migrationsDirPath = "../../../migrations/scylladb/changelog"
	)

	r := require.New(t)
	host, set := os.LookupEnv(hostEnvironment)
	r.True(set, fmt.Sprintf("variable %s must be set", hostEnvironment))

	var dbOpts []scylladb.ConnectorOption
	if portStr, set := os.LookupEnv(portEnvironment); set {
		port, err := strconv.ParseUint(portStr, 10, 16)
		r.NoError(err, "parse port number")
		dbOpts = append(dbOpts, scylladb.WithPort(uint16(port)))
	}
	if keyspace, set := os.LookupEnv(keyspaceEnvironment); set {
		dbOpts = append(dbOpts, scylladb.WithKeyspace(keyspace))
	}
	if username, set := os.LookupEnv(usernameEnvironment); set {
		if password, set := os.LookupEnv(passwordEnvironment); set {
			dbOpts = append(dbOpts, scylladb.WithAuthentication(username, password))
		}
	}

	session, err := scylladb.Connect([]string{host}, dbOpts...)
	r.NoError(err, "connect to scylladb as migrator")
	r.NotNil(session)
	defer session.Close()

	migrationsLockConfig := &migrate.MigrationLockConfig{
		LocksTableName: "migrations_lock_table",
		LockName:       "migrations_lock",
		LockTTLSeconds: 1,
	}
	err = migrate.MigrateBySession(ctx, session.Session, migrationsDirPath, migrationsLockConfig)
	dir, errDir := os.Getwd()
	require.NoError(t, errDir)
	require.NoError(t, err, dir)
	require.NoError(t, err, "migrations")
}

func connect(ctx context.Context, t *testing.T) *scylladb.Session {
	const (
		intTestEnabled      = "INT_TEST_EVENTSLOG_SCYLLA_ENABLED"
		hostEnvironment     = "INT_TEST_EVENTSLOG_SCYLLA_HOST"
		portEnvironment     = "INT_TEST_EVENTSLOG_SCYLLA_PORT"
		usernameEnvironment = "INT_TEST_EVENTSLOG_SCYLLA_USERNAME"
		passwordEnvironment = "INT_TEST_EVENTSLOG_SCYLLA_PASSWORD"
		keyspaceEnvironment = "INT_TEST_EVENTSLOG_SCYLLA_KEYSPACE_NAME"
	)

	if _, set := os.LookupEnv(intTestEnabled); !set {
		t.Skip("scylladb integration tests are disabled")
	}

	r := require.New(t)
	host, set := os.LookupEnv(hostEnvironment)
	r.True(set, fmt.Sprintf("variable %s must be set", hostEnvironment))

	var dbOpts []scylladb.ConnectorOption
	if portStr, set := os.LookupEnv(portEnvironment); set {
		port, err := strconv.ParseUint(portStr, 10, 16)
		r.NoError(err, "parse port number")
		dbOpts = append(dbOpts, scylladb.WithPort(uint16(port)))
	}
	if keyspace, set := os.LookupEnv(keyspaceEnvironment); set {
		dbOpts = append(dbOpts, scylladb.WithKeyspace(keyspace))
	}
	if username, set := os.LookupEnv(usernameEnvironment); set {
		if password, set := os.LookupEnv(passwordEnvironment); set {
			dbOpts = append(dbOpts, scylladb.WithAuthentication(username, password))
		}
	}

	db, err := scylladb.Connect([]string{host}, dbOpts...)
	r.NoError(err, "connect to scylladb")
	r.NotNil(db)
	r.NoError(db.Ping(ctx))
	return db
}
