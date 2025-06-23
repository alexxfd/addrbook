package postgresql

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"tools/errors"

	"github.com/google/uuid"
)

func getPlaceholdersString(num int) string {
	res := make([]string, num)
	for i := range res {
		res[i] = fmt.Sprintf("$%d", i+1)
	}
	return strings.Join(res, ", ")
}

func filter(m map[string]interface{}, excluded ...string) map[string]interface{} {
	for _, name := range excluded {
		delete(m, name)
	}
	return m
}

func newID() id {
	return uuid.New()
}

func parseStrID(s string) (id, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		err = errors.Wrap(errors.ErrInvalidArgument, err.Error())
	}

	return id, err
}

type (
	execer interface {
		ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error)
	}

	querier interface {
		QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
		QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	}

	id = uuid.UUID
)
