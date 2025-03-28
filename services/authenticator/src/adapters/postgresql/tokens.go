package postgresql

import (
	"context"
	"database/sql"
	"fmt"

	"authenticator/src/types"

	"tools/errors"
	pg "tools/infrastructure/postgresql"
)

func addToken(ctx context.Context, exec execer, token id, userID types.UserID) error {
	const query = "insert into tokens (token, user_id) values ($1, $2)"
	wasAdded, err := pg.HandleResult(exec.ExecContext(ctx, query, token, userID))

	if err == nil && !wasAdded {
		err = errors.Wrapf(errors.ErrInternalError, "user was not created")
	}

	return err
}

// TODO addrbook: запилить функционал работы с таблицей токенов
