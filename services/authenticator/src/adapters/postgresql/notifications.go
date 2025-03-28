package postgresql

import (
	"context"
	"database/sql"
	"fmt"

	"tools/errors"
	pg "tools/infrastructure/postgresql"
)

func addNotification(ctx context.Context, exec execer, n *notification) error {
	const queryFormat = "insert into notifications (%s) values (%s)"

	namedArgs := n.GetNamedArgs()
	args, values := getArgsValuesStrBynamedArgs(namedArgs)

	query := fmt.Sprintf(queryFormat, args, values)

	wasAdded, err := pg.HandleResult(exec.ExecContext(ctx, query, namedArds...))

	if err == nil && !wasAdded {
		err = errors.Wrapf(errors.ErrInternalError, "notification was not created")
	}

	return err
}

// TODO addrbook: запилить методы сохранения, чтения и удаления событий
