package postgresql

import (
	"context"
	"database/sql"
	"fmt"

	"authenticator/src/types"

	"tools/errors"
	pg "tools/infrastructure/postgresql"
)

func addUser(ctx context.Context, exec execer, u *user) error {
	const queryFormat = "insert into users (%s) values (%s)"

	namedArgs := u.GetNamedArgs()
	args, values := getArgsValuesStrBynamedArgs(namedArgs)

	query := fmt.Sprintf(queryFormat, args, values)

	wasAdded, err := pg.HandleResult(exec.ExecContext(ctx, query, namedArds...))

	if err == nil && !wasAdded {
		err = errors.Wrapf(errors.ErrInternalError, "user was not created")
	}

	return err
}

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

	argsToScan, err := getScanArgs(res.GetNamedArgs(), columns)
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

// TODO addrbook: запилить функционал работы с таблицей пользаков
