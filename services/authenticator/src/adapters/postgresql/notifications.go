package postgresql

import (
	"context"
	"fmt"

	"tools/errors"
	pg "tools/infrastructure/postgresql"
)

func addNotification(ctx context.Context, exec execer, n *notification) error {
	const queryFormat = "insert into notifications (%s) values (%s)"

	argsStr, values := GetNamesAndValuesFromArgsMap(n.GetArgsMap())
	query := fmt.Sprintf(queryFormat, argsStr, GetPlaceholdersString(len(values)))

	wasAdded, err := pg.HandleExecResult(exec.ExecContext(ctx, query, values...))

	if err == nil && !wasAdded {
		err = errors.Wrapf(errors.ErrInternalError, "notification was not created")
	}

	return err
}

func getAllNotifications(ctx context.Context, q querier, limit uint64, querySuffix string) (res []notification, err error) {
	query := "select * from notifications "

	if limit > 0 {
		query += fmt.Sprintf("limit %d ", limit)
	}

	rows, err := q.QueryContext(ctx, query+querySuffix)
	err = pg.HandleQueryResultWithScan[notification](rows, err, &res)
	return
}

func deleteNotification(ctx context.Context, exec execer, notificationID id) error {
	const query = "delete from notifications where id=$1"

	wasRemoved, err := pg.HandleExecResult(exec.ExecContext(ctx, query, notificationID))
	if err == nil && !wasRemoved {
		err = errors.ErrNotFound
	}

	return nil
}

func deleteAllNotifications(ctx context.Context, exec execer) error {
	const query = "delete from notifications"

	_, err := exec.ExecContext(ctx, query, notificationID)

	return pg.ConvertPgError(err)
}
