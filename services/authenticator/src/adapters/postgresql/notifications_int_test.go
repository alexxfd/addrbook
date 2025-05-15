//go:build integration
// +build integration

package postgresql

import (
	"context"
	"time"

	"tools/infrastructure/postgresql"

	"github.com/stretchr/testify/require"
	"testing"
)

func testNotifications(t *testing.T, db *postgresql.DB) {
	var (
		ctx = context.Background()

		testNotifications = []notification{
			{id: newID(), login: "vasya", action: 1, ts: time.Now().Add(10 * time.Millisecond).UTC().Round(20 * time.Millisecond)},
			{id: newID(), login: "petya", action: 1, ts: time.Now().Add(20 * time.Millisecond).UTC().Round(20 * time.Millisecond)},
			{id: newID(), login: "ignat", action: 1, ts: time.Now().Add(30 * time.Millisecond).UTC().Round(20 * time.Millisecond)},
			{id: newID(), login: "admin", action: 1, ts: time.Now().Add(40 * time.Millisecond).UTC().Round(20 * time.Millisecond)},
		}
	)

	r := require.New(t)

	_, err := postgresql.HandleExecResult(db.ExecContext(ctx, "delete from notifications"))
	r.NoError(err)

	for i := range testNotifications {
		n := &testNotifications[i]
		num, err := addNotification(ctx, db, n)
		r.NoError(err, i)
		n.num = num
	}

	notifications, err := getNotifications(ctx, db, 2, "")
	r.NoError(err)
	compareNotifications(t, testNotifications[0:2], notifications)

	r.NoError(deleteNotificationsByNumber(ctx, db, []uint64{testNotifications[1].num, testNotifications[3].num}))

	notifications, err = getNotifications(ctx, db, 2, "")
	r.NoError(err)
	compareNotifications(t, []notification{testNotifications[0], testNotifications[2]}, notifications)

	r.NoError(deleteNotificationsByNumber(ctx, db, []uint64{testNotifications[0].num, testNotifications[2].num}))

	notifications, err = getNotifications(ctx, db, 2, "")
	r.NoError(err)
	r.Empty(notifications)
}

func compareNotifications(t *testing.T, exp, act []notification) {
	r := require.New(t)
	r.Equal(len(exp), len(act))

	for i := range exp {
		r.Equal(exp[i].ts.UnixMilli(), act[i].ts.UnixMilli(), i)
		act[i].ts = exp[i].ts
		r.Equal(exp[i], act[i], i)
	}
}
