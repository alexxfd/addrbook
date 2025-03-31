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

	wasAdded, err := pg.HandleResult(exec.ExecContext(ctx, query, values...))

	if err == nil && !wasAdded {
		err = errors.Wrapf(errors.ErrInternalError, "user was not created")
	}

	return err
}

func getUserIdByLoginAndPassword(ctx context.Context, q querier, login, password string, querySuffix string) (res id, err error) {
	const query = "select user_id from users where login = $1 "

	var userPassword string

	err = pg.ConvertPgError(q.QueryRowContext(ctx, query+querySuffix, login).Scan(&res, &userPassword))
	if err == nil && userPassword != password {
		// Есть пользователь с таком логином, но другим паролем
		res, err = id{}, errors.ErrNotFound
	}

	return
}

func getUserLogins(ctx context.Context, q querier) ([]string, error) {
	const query = "select id from users"

	var logins []string
	rows, err := q.QueryContext(ctx, query)

	// TODO addrbook: ? придумать что-нибудь поэлегантнее (или нех конкурировать с sqlx-ом) ?
	err = pg.HandleQuery(rows, err, func(_ []string, scan pg.RowScanner) error {
		var login string

		if errScan := rows.Scan(&login); errScan != nil {
			return errors.Wrapf(errors.ErrInternalError, "db row scan error: %s", errScan.Error())
		}

		logins = append(logins, login)

		return nil
	})

	return logins, nil
}

// TODO addrbook: запилить функционал работы с таблицей пользаков
