//go:build integration
// +build integration

package postgresql

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"sync"
	"time"

	"authenticator/src/types"

	"tools/errors"
	"tools/infrastructure/postgresql"
	toolsTypes "tools/types"

	"testing"

	"github.com/stretchr/testify/require"
)

func TestAuth(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	db := connectToDb(ctx, t)

	testUsers(t, db)
	testTokens(t, db)
	testNotifications(t, db)

	adp := New(db)

	testUsersMap := map[string]string{
		"Вася":  "qwerty",
		"Петя":  "megasecret",
		"Сидор": "megastrongpassword",
		"admin": "admin",
	}

	r := require.New(t)

	for login, password := range testUsersMap {
		r.NoError(adp.CreateUser(ctx, login, password), login)
	}

	logins, err := adp.UsersLoginList(ctx)
	r.NoError(err)
	r.Equal(len(testUsersMap), len(logins))

	for _, l := range logins {
		_, ok := testUsersMap[l]
		r.True(ok, l)
	}

	testTokensMap := make(map[toolsUUID]string, len(testUsersMap))
	for login, password := range testUsersMap {
		token, err := adp.CreateToken(ctx, login, password)
		r.NoError(err, login)

		testTokensMap[token] = login

		l, err := adp.GetLoginByToken(ctx, token)
		r.NoError(err, login)
		r.Equal(login, l, login)

		r.NoError(adp.DeleteToken(ctx, token), login)
		l, err = adp.GetLoginByToken(ctx, token)
		r.Empty(l)
		r.ErrorIs(err, errors.ErrNotFound)

		token, err = adp.CreateToken(ctx, login, "fakePassword")
		r.Empty(token, login)
		r.ErrorIs(err, errors.ErrAccessDenied)

		token, err = adp.CreateToken(ctx, "fake login", password)
		r.Empty(token, login)
		r.ErrorIs(err, errors.ErrNotFound)
		l, err = adp.GetLoginByToken(ctx, token)
		r.Empty(l)
		r.ErrorIs(err, errors.ErrNotFound)
	}

	for _, l := range logins {
		r.NoError(adp.DeleteUser(ctx, l), l)
	}

	logins, err = adp.UsersLoginList(ctx)
	r.NoError(err)
	r.Empty(logins)

	var isHandled bool
	expectMask := types.UserActionCreated.ToUint() | types.UserActionDeleted.ToUint() | types.UserActionLogin.ToUint() | types.UserActionLogout.ToUint()
	expectMaskMap := make(map[string]uint8, len(testUsersMap))
	for login := range testUsersMap {
		expectMaskMap[login] = expectMask
	}
	actualMaskMap := make(map[string]uint8, len(testUsersMap))

	var lock sync.Mutex
	eventsMap := make(map[toolsUUID]types.EventDTO)
	handler := func(ctx context.Context, ev *types.EventDTO) bool {
		lock.Lock()
		defer lock.Unlock()

		r.NotNil(ev)
		_, ok := eventsMap[ev.Id]
		r.False(ok, ev.Login)
		m := actualMaskMap[ev.Login]
		actualMaskMap[ev.Login] = m | ev.Action.ToUint()
		eventsMap[ev.Id] = *ev

		return isHandled || ev.Number%2 == 0
	}
	r.NoError(adp.HandleEvents(ctx, handler, 1024))
	r.Equal(4*len(testUsersMap), len(eventsMap))
	r.Equal(expectMaskMap, actualMaskMap)

	isHandled = true
	eventsMap = make(map[toolsUUID]types.EventDTO)
	r.NoError(adp.HandleEvents(ctx, handler, 1024))
	r.Equal(2*len(testUsersMap), len(eventsMap))

	for id, ev := range eventsMap {
		r.Equal(uint64(1), ev.Number%2, id)
	}

	eventsMap = make(map[toolsUUID]types.EventDTO)
	r.NoError(adp.HandleEvents(ctx, handler, 1024))
	r.Empty(eventsMap)

	r.NoError(db.Close())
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

	var dbOpts []postgresql.ConnectorOption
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

type (
	toolsUUID = toolsTypes.UUID
)
