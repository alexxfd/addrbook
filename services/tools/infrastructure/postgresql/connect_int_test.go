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

	"github.com/google/uuid"

	"testing"

	"github.com/stretchr/testify/require"
)

func TestConnect(t *testing.T) {
	var (
		usersTest = []user{
			{uuid.New(), "Вася"},
			{uuid.New(), "Петя"},
			{uuid.New(), "Сидор"},
			{uuid.New(), "Игнат"},
			{uuid.New(), "Гаврила"},
			{uuid.New(), "Васисуалий"},
			{uuid.New(), "Акакий"},
		}
	)

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	db := connectToDb(ctx, t)

	var wasPrepared bool
	t.Run("table prepare", func(t *testing.T) {
		r := require.New(t)

		// Подготовка пустой таблицы
		if _, err := db.ExecContext(ctx, "DROP TABLE users"); err != nil {
			r.Equal("42P01", getPgErrorState(err))
		}

		const tableUsersCreateQuery = `CREATE TABLE users (
			id UUID PRIMARY KEY,
			name VARCHAR(20) NOT NULL
		)`

		_, err := HandleExecResult(db.ExecContext(ctx, tableUsersCreateQuery))
		r.NoError(err)

		_, err = HandleExecResult(db.ExecContext(ctx, tableUsersCreateQuery))
		r.ErrorIs(err, errors.ErrAlreadyExists)

		// Заполнение таблицы
		for i, u := range usersTest {
			created, err := HandleExecResult(db.ExecContext(ctx, "INSERT INTO users (id, name) VALUES ($1, $2)", u.id, u.name))
			r.NoError(err, i)
			r.True(created, i)
		}

		wasPrepared = true
	})

	require.True(t, wasPrepared, "DB tables prepare")

	checkUsers := func(t *testing.T, expectedUsers []user) {
		r := require.New(t)

		rows, err := db.QueryContext(ctx, "SELECT * FROM users")

		var users []user
		err = HandleQueryResultWithScan(rows, err, &users)
		r.NoError(err)
		r.Equal(len(expectedUsers), len(users))

		expected := make(map[uuid.UUID]user, len(expectedUsers))
		for _, u := range expectedUsers {
			expected[u.id] = u
		}

		actual := make(map[uuid.UUID]user, len(users))
		for _, u := range users {
			actual[u.id] = u
		}

		r.Equal(expected, actual)
	}

	t.Run("result handling check", func(t *testing.T) {
		checkUsers(t, usersTest)
	})

	t.Run("failed transaction check", func(t *testing.T) {
		r := require.New(t)

		errTest := errors.New("test error")
		err := WithTx(ctx, db, func(ctx context.Context, tx *Tx) error {
			r.NotNil(tx)
			_, err := HandleExecResult(tx.ExecContext(ctx, "DELETE FROM users"))
			r.NoError(err)

			const query = "select password from users where login = $1 "
			var count int64 = -123
			r.NoError(ConvertPgError(tx.QueryRowContext(ctx, "SELECT count(*) FROM users").Scan(&count)))
			r.Equal(int64(0), count)
			return errTest
		})

		r.ErrorIs(err, errTest)
		checkUsers(t, usersTest)
	})

	t.Run("successful transaction check", func(t *testing.T) {
		r := require.New(t)

		err := WithTx(ctx, db, func(ctx context.Context, tx *Tx) error {
			r.NotNil(tx)
			_, err := HandleExecResult(tx.ExecContext(ctx, "DELETE FROM users"))
			r.NoError(err)

			const query = "select password from users where login = $1 "
			var count int64 = -123
			r.NoError(ConvertPgError(tx.QueryRowContext(ctx, "SELECT count(*) FROM users").Scan(&count)))
			r.Equal(int64(0), count)
			return nil
		})

		r.NoError(err)
		checkUsers(t, nil)
	})

	require.NoError(t, db.Close())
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

func getPgErrorState(err error) string {
	if err != nil {
		if sqlState, ok := err.(interface{ SQLState() string }); ok {
			return sqlState.SQLState()
		}
	}

	return ""
}

func (u *user) GetArgsMap(excludedCols ...string) map[string]interface{} {
	res := map[string]interface{}{"id": &u.id, "name": &u.name}
	for _, name := range excludedCols {
		delete(res, name)
	}
	return res
}

type (
	user struct {
		id   uuid.UUID
		name string
	}
)

const (
	pgIntTestEnabled      = "INT_TEST_PG_ENABLED"
	pgHostEnvironment     = "INT_TEST_PG_HOST"
	pgPortEnvironment     = "INT_TEST_PG_PORT"
	pgUsernameEnvironment = "INT_TEST_PG_USERNAME"
	pgPasswordEnvironment = "INT_TEST_PG_PASSWORD"
	pgDbNameEnvironment   = "INT_TEST_PG_DB_NAME"
)
