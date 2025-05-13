package postgresql

import (
	"context"
	"fmt"

	"tools/errors"
	pg "tools/infrastructure/postgresql"
)

func addUser(ctx context.Context, exec execer, u *user) error {
	const queryFormat = "insert into users (%s) values (%s)"

	argsStr, values := GetNamesAndValuesFromArgsMap(u.GetArgsMap())

	query := fmt.Sprintf(queryFormat, argsStr, GetPlaceholdersString(len(values)))

	wasAdded, err := pg.HandleExecResult(exec.ExecContext(ctx, query, values...))

	if err == nil && !wasAdded {
		err = errors.Wrapf(errors.ErrInternalError, "user was not created")
	}

	return err
}

func deleteUser(ctx context.Context, exec execer, login string) error {
	query := "delete from users where login=$1"

	wasRemoved, err := pg.HandleExecResult(exec.ExecContext(ctx, query, login))

	if err == nil && !wasRemoved {
		err = errors.ErrNotFound
	}

	return err
}

func getUserPassword(ctx context.Context, q querier, login string, querySuffix string) (password string, err error) {
	const query = "select password from users where login = $1 "
	err = pg.ConvertPgError(q.QueryRowContext(ctx, query+querySuffix, login).Scan(&password))
	return
}

func getUserLogins(ctx context.Context, q querier) (logins []string, err error) {
	const query = "select id from users"

	rows, err := q.QueryContext(ctx, query)

	err = pg.HandleAndCloseQueryResult(rows, err, func(_ []string, scan pg.RowScanner) error {
		var login string

		if errScan := rows.Scan(&login); errScan != nil {
			return errors.Wrapf(errors.ErrInternalError, "db row scan error: %s", errScan.Error())
		}

		logins = append(logins, login)

		return nil
	})

	return logins, nil
}

func (u *user) GetArgsMap(excluded ...string) map[string]interface{} {
	res := map[string]interface{}{"login": &u.login, "password": &u.password}
	return filter(res, excluded...)
}

type (
	user struct {
		login    string
		password string
	}
)
