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

/*
func getUserByLogin(ctx context.Context, q querier, login string, querySuffix string) (res user, err error) {
	const query = "select * from users where login = $1 "

	rows, err := q.QueryContext(ctx, query+querySuffix, login)
	if err != nil {
		err = pg.ConvertPgError(err)
		return
	}
	defer rows.Close()

	var handled bool

	// TODO addrbook: вынести разбор rows-ов в tools
	columns, err := rows.Columns()
	if err != nil {
		err = errors.Wrapf(errors.ErrInternalError, "retrieving sql table column names: %s", err.Error())
		return
	}

	argsToScan, err := getScanArgs(res.GetArgsToStore(), columns)
	for rows.Next() {
		if handled {
			err = errors.New(errors.ErrInternalError, "multiple users with same login")
			return
		}

		if errScan := rows.Scan(argsToScan...); errScan != nil {
			err = errors.Wrapf(errors.ErrInternalError, "db row scan error: %s", errScan.Error())
			return
		}

		handled = true
	}

	// Check for errors from iterating over rows.
	if errRows := rows.Err(); errRows != nil {
		err = errors.Wrap(pg.ConvertPgError(errRows), "db rows iteration error")
		return
	}

	if !handled {
		err = errors.ErrNotFound
	}

	return
}
*/

// TODO addrbook: запилить методы сохранения, чтения и удаления событий
