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

func testTokens(t *testing.T, db *postgresql.DB) {
	var (
		ctx = context.Background()

		testUsers = []user{
			{login: "Вася", password: "qwerty"},
			{login: "Петя", password: "megasecret"},
			{login: "Сидор", password: "megastrongpassword"},
			{login: "admin", password: "admin"},
		}

		testTokens = map[string]id{
			"Вася":  newID(),
			"Петя":  newID(),
			"Сидор": newID(),
			"admin": newID(),
		}
	)

	r := require.New(t)

	for i, u := range testUsers {
		r.NoError(addUser(ctx, db, &u), i)
	}

	for login, token := range testTokens {
		r.NoError(addToken(ctx, db, token, login), login)
		l, err := getLoginByToken(ctx, db, token)
		r.NoError(err, login)
		r.Equal(login, l)
	}

	for login, token := range testTokens {
		l, err := deleteTokenAndGetLogin(ctx, db, token)
		r.NoError(err, login)
		r.Equal(login, l, login)

		_, err = deleteTokenAndGetLogin(ctx, db, token)
		r.ErrorIs(err, errors.ErrNotFound, login)
	}

	for i, u := range testUsers {
		r.NoError(deleteUser(ctx, db, u.login), i)
	}
}
