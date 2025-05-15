package postgresql

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"tools/errors"
	"tools/infrastructure/postgresql"
)

func addNotification(ctx context.Context, q querier, n *notification) (uint64, error) {
	const queryFormat = "insert into notifications (%s) values (%s) returning num"

	argsStr, values := GetNamesAndValuesFromArgsMap(n.GetArgsMap("num"))
	query := fmt.Sprintf(queryFormat, argsStr, GetPlaceholdersString(len(values)))

	var num uint64
	err := postgresql.ConvertPgError(q.QueryRowContext(ctx, query, values...).Scan(&num))
	return num, err
}

func getNotifications(ctx context.Context, q querier, limit uint64, querySuffix string) (res []notification, err error) {
	query := "select * from notifications " + querySuffix

	if limit > 0 {
		query += fmt.Sprintf(" limit %d ", limit)
	}

	rows, err := q.QueryContext(ctx, query)
	err = postgresql.HandleQueryResultWithScan[notification](rows, err, &res)
	return
}

func deleteNotificationsByNumber(ctx context.Context, exec execer, numbers []uint64) error {
	const queryFormat = "delete from notifications where num in (%s)"

	if len(numbers) == 0 {
		return nil
	}

	strNumbers := make([]string, 0, len(numbers))
	for _, num := range numbers {
		strNumbers = append(strNumbers, strconv.FormatUint(num, 10))
	}

	wasRemoved, err := postgresql.HandleExecResult(exec.ExecContext(ctx, fmt.Sprintf(queryFormat, strings.Join(strNumbers, ", "))))
	if err == nil && !wasRemoved {
		err = errors.ErrNotFound
	}

	return nil
}

// TODO addrbook: ? выпилить ?
func deleteNotificationByMaxNumber(ctx context.Context, exec execer, maxNumber uint64) error {
	const query = "delete from notifications where num<=$1"

	wasRemoved, err := postgresql.HandleExecResult(exec.ExecContext(ctx, query, maxNumber))
	if err == nil && !wasRemoved {
		err = errors.ErrNotFound
	}

	return nil
}

// TODO addrbook: ? выпилить ?
func deleteAllNotifications(ctx context.Context, exec execer) error {
	const query = "delete from notifications"

	_, err := exec.ExecContext(ctx, query)

	return postgresql.ConvertPgError(err)
}

func (n *notification) GetArgsMap(excluded ...string) map[string]interface{} {
	res := map[string]interface{}{"num": &n.num, "id": &n.id, "login": &n.login, "action": &n.action, "ts": &n.ts}
	return filter(res, excluded...)
}

type (
	notification struct {
		num    uint64
		id     id
		login  string
		action uint8
		ts     time.Time
	}
)
