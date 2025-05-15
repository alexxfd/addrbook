package postgresql

import (
	"context"

	"tools/errors"
	pg "tools/infrastructure/postgresql"
)

func addToken(ctx context.Context, exec execer, token id, login string) error {
	const query = "insert into tokens (token, login) values ($1, $2)"
	wasAdded, err := pg.HandleExecResult(exec.ExecContext(ctx, query, token, login))

	if err == nil && !wasAdded {
		err = errors.Wrapf(errors.ErrInternalError, "token was not created")
	}

	return err
}

func deleteTokenAndGetLogin(ctx context.Context, q querier, token id) (login string, err error) {
	const query = "delete from tokens where token=$1 returning login"
	err = pg.ConvertPgError(q.QueryRowContext(ctx, query, token).Scan(&login))
	return
}

func getLoginByToken(ctx context.Context, q querier, token id) (login string, err error) {
	const query = "select login from tokens where token=$1"
	err = pg.ConvertPgError(q.QueryRowContext(ctx, query, token).Scan(&login))
	return
}
