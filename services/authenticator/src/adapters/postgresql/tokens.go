package postgresql

import (
	"context"

	"authenticator/src/types"

	"tools/errors"
	pg "tools/infrastructure/postgresql"
)

func addToken(ctx context.Context, exec execer, token id, userID types.UserID) error {
	const query = "insert into tokens (token, user_id) values ($1, $2)"
	wasAdded, err := pg.HandleExecResult(exec.ExecContext(ctx, query, token, userID))

	if err == nil && !wasAdded {
		err = errors.Wrapf(errors.ErrInternalError, "token was not created")
	}

	return err
}

func deleteToken(ctx context.Context, exec execer, token id) error {
	const query = "delete from tokens where token = $1"
	wasRemoved, err := pg.HandleExecResult(exec.ExecContext(ctx, query, token))

	if err == nil && !wasRemoved {
		err = errors.ErrNotFound
	}

	return err
}

// TODO addrbook: запилить функционал работы с таблицей токенов
