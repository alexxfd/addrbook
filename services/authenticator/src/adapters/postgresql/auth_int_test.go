//go:build integration
// +build integration

package postgresql

import (
	"context"
	"time"

	"tools/infrastructure/postgresql"

	"testing"
)

func TestAuth(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	db := connectToDb(ctx, t)

	// TODO addrbook: запилить тесты функционала адаптера (? или лучше отдельно функций ?)
	t.Fatal("TODO addrbook: implement")
}

func connectToDb(ctx context.Context, t *testing.T) *postgresql.DB {
	const (
		pgIntTestEnabled      = "INT_TEST_PG_ENABLED"
		pgHostEnvironment     = "INT_TEST_PG_HOST"
		pgPortEnvironment     = "INT_TEST_PG_PORT"
		pgUsernameEnvironment = "INT_TEST_PG_USERNAME"
		pgPasswordEnvironment = "INT_TEST_PG_PASSWORD"
		pgDbNameEnvironment   = "INT_TEST_PG_DB_NAME"
	)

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
		dbOpts = append(dbOpts, postgresql.WithPort(uint16(port)))
	}
	if dbname, set := os.LookupEnv(pgDbNameEnvironment); set {
		dbOpts = append(dbOpts, postgresql.WithDatabase(dbname))
	}
	if username, set := os.LookupEnv(pgUsernameEnvironment); set {
		if password, set := os.LookupEnv(pgPasswordEnvironment); set {
			dbOpts = append(dbOpts, postgresql.WithAuthentication(username, password))
		}
	}

	db, err := postgresql.ConnectToDB(host, dbOpts...)
	r.NoError(err, "connect to postgresql")
	r.NotNil(db)
	r.NoError(db.PingContext(ctx), "ping postgresql connection")
	return db
}
