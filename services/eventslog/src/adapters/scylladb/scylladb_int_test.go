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

	"tools/errors"
	"tools/infrastructure/scylladb"
	"tools/log"
	"tools/observability/tracing"
	"tools/infrastructure/scylladb"
	toolsTypes "tools/types"

	"testing"

	"github.com/stretchr/testify/require"
)

func TestAdapter(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	adp := New(connect(ctx, t))

	t.Fatal("TODO addrbook: implement")
}

func connect(ctx context.Context,t *testing.T) *scylladb.Session {
	t.Fatal("TODO addrbook: implement")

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
