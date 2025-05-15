//go:build integration
// +build integration

package postgresql

import (
	"context"

	"tools/errors"
	"tools/infrastructure/postgresql"

	"testing"

	"github.com/stretchr/testify/require"
)

func testUsers(t *testing.T, db *postgresql.DB) {
	var (
		ctx = context.Background()

		testUsers = []user{
			{login: "Вася", password: "qwerty"},
			{login: "Петя", password: "megasecret"},
			{login: "Сидор", password: "megastrongpassword"},
			{login: "admin", password: "admin"},
		}
	)

	r := require.New(t)

	_, err := postgresql.HandleExecResult(db.ExecContext(ctx, "delete from users"))
	r.NoError(err)

	usersMap := make(map[string]*user, len(testUsers))
	for i, u := range testUsers {
		r.NoError(addUser(ctx, db, &u), i)

		localU := u
		usersMap[u.login] = &localU
	}

	logins, err := getUserLogins(ctx, db)
	r.NoError(err)
	r.Equal(len(testUsers), len(logins))

	for i, login := range logins {
		u, ok := usersMap[login]
		r.True(ok, i)

		password, err := getUserPassword(ctx, db, login, "")
		r.NoError(err, i)
		r.Equal(u.password, password, i)
	}

	for i, login := range logins {
		r.NoError(deleteUser(ctx, db, login), i)
		_, err := getUserPassword(ctx, db, login, "")
		r.ErrorIs(err, errors.ErrNotFound, i)
	}

	logins, err = getUserLogins(ctx, db)
	r.NoError(err)
	r.Empty(logins)
}
