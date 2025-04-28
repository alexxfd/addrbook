//go:build integration
// +build integration

package postgresql

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"time"

	"tools/errors"

	"testing"

	"github.com/stretchr/testify/require"
)

func TestConnect(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	db := connectToDb(ctx, t)

	var wasPrepared bool
	t.Run("tables prepare", func(t *testing.T) {
		const tableUsersCreateQuery = `CREATE TABLE users (
			id UUID PRIMARY KEY,
			name VARCHAR(20) NOT NULL
		)`

		r := require.New(t)

		_, err := HandleExecResult(db.ExecContext(ctx, tableUsersCreateQuery))
		if errors.Is(err, errors.ErrAlreadyExists) {
			_, err = HandleExecResult(db.ExecContext(ctx, "TRUNCATE TABLE users"))
		}
		r.NoError(err)

		wasPrepared = true
	})

	require.True(t, wasPrepared, "DB tables prepare")

	t.Run("tables drop", func(t *testing.T) {
		r := require.New(t)
		tableNames := []string{"users"}

		for _, name := range tableNames {
			_, err := HandleExecResult(db.ExecContext(ctx, fmt.Sprintf("DROP TABLE %s", name)))
			r.NoError(err, name)
		}
	})

	t.Fatal("TODO addrbook: запилить тесты")
}

func connectToDb(ctx context.Context, t *testing.T) *DB {
	if _, set := os.LookupEnv(pgIntTestEnabled); !set {
		t.Skip("postgresql integration tests are disabled")
	}

	r := require.New(t)
	host, set := os.LookupEnv(pgHostEnvironment)
	r.True(set, fmt.Sprintf("variable %s must be set", pgHostEnvironment))

	var dbOpts []ConnectorOption
	if portStr, set := os.LookupEnv(pgPortEnvironment); set {
		port, err := strconv.ParseUint(portStr, 10, 16)
		r.NoError(err, "parse port number")
		dbOpts = append(dbOpts, WithPort(uint16(port)))
	}
	if dbname, set := os.LookupEnv(pgDbNameEnvironment); set {
		dbOpts = append(dbOpts, WithDatabase(dbname))
	}
	if username, set := os.LookupEnv(pgUsernameEnvironment); set {
		if password, set := os.LookupEnv(pgPasswordEnvironment); set {
			dbOpts = append(dbOpts, WithAuthentication(username, password))
		}
	}

	db, err := ConnectToDB(host, dbOpts...)
	r.NoError(err, "connect to postgresql")
	r.NotNil(db)
	r.NoError(db.PingContext(ctx), "ping postgresql connection")
	return db
}

/*func connectToDb(ctx context.Context, t *testing.T) *Connector {
	host, set := os.LookupEnv(pgHostEnvironment)
	if !set {
		t.Skipf("environment variable with postgresql host (%s) is not set", pgHostEnvironment)
		return nil
	}

	r := require.New(t)

	var dbOpts []ConnectorOption
	if username, set := os.LookupEnv(pgUsernameEnvironment); set {
		dbOpts = append(dbOpts, WithAuthentication(username, os.Getenv(pgPasswordEnvironment)))
	}
	if portStr, set := os.LookupEnv(pgPortEnvironment); set {
		port, err := strconv.ParseUint(portStr, 10, 16)
		r.NoError(err, "parse port number")
		dbOpts = append(dbOpts, WithPort(uint16(port)))
	}
	if dbname, set := os.LookupEnv(pgDbNameEnvironment); set {
		dbOpts = append(dbOpts, WithDatabase(dbname))
	}

	db, err := ConnectToDB(host, dbOpts...)
	r.NoError(err, "connect to postgresql")
	r.NoError(db.PingContext(ctx), "ping postgresql connection")
	return db
}*/

const (
	pgIntTestEnabled      = "INT_TEST_PG_ENABLED"
	pgHostEnvironment     = "INT_TEST_PG_HOST"
	pgPortEnvironment     = "INT_TEST_PG_PORT"
	pgUsernameEnvironment = "INT_TEST_PG_USERNAME"
	pgPasswordEnvironment = "INT_TEST_PG_PASSWORD"
	pgDbNameEnvironment   = "INT_TEST_PG_DB_NAME"
)
