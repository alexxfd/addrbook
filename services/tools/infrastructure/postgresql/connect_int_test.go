//go:build integration
// +build integration

package postgresql

import (
	// "context"
	// "os"
	// "strconv"

	"testing"

	"github.com/stretchr/testify/require"
)

func TestConnect(t *testing.T) {
	r := require.New(t)
	r.FailNow("TODO addrbook: запилить или убрать")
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
	pgHostEnvironment     = "INT_TEST_PG_HOST"
	pgPortEnvironment     = "INT_TEST_PG_PORT"
	pgUsernameEnvironment = "INT_TEST_PG_USERNAME"
	pgPasswordEnvironment = "INT_TEST_PG_PASSWORD"
	pgDbNameEnvironment   = "INT_TEST_PG_DB_NAME"
)
