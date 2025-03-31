package postgresql

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"tools/errors"

	"github.com/google/uuid"
)

// TODO addrbook: вынести в tools или выпилить
/*func getArgsValuesStrBynamedArgs(namedArds []sql.Named) (string, string) {
	const sep = ", "

	args, values := make([]string, 0, len(namedArds)), make([]string, 0, len(namedArds))
	for _, arg := range namedArgs {
		args = append(args, arg.Name)
		values = append(values, "@"+arg.Name)
	}

	return strings.Join(args, sep), strings.Join(values, sep)
}

func getScanArgs(argsMap map[string]interface{}, columns []string) ([]interface{}, error) {
	res := make([]interface{}, 0, len(argsMap))

	for _, colName := range columns {
		arg, ok := argsMap[colName]
		if !ok {
			return nil, errors.Newf("unable to handle column %s: no corresponding field", colName)
		}

		res = append(res, arg)
	}

	return res, nil
}*/

// TODO addrbook: вынести в tools
func GetPlaceholdersString(num int) string {
	res := make([]string, num)
	for i := range res {
		res[i] = fmt.Sprintf("$%d", i+1)
	}
	return strings.Join(res, ", ")
}

func GetNamesAndValuesFromArgsMap(args map[string]interface{}) (string, []interface{}) {
	names := make([]string, 0, len(args))
	values := make([]interface{}, 0, len(args))

	for argName, argValue := range args {
		names = append(names, argName)
		values = append(values, argValue)
	}

	return strings.Join(names, ", "), values
}

func (n notification) GetArgsMap() map[string]interface{} {
	return map[string]interface{}{"id": &n.id, "user_id": &n.userID, "action": &n.action, "ts": &n.ts}
}

func (u *user) GetArgsMap() map[string]interface{} {
	return map[string]interface{}{"id": &u.id, "login": &u.login, "password": &u.password}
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
	user struct {
		id       id
		login    string
		password string
	}

	notification struct {
		id     id
		userID id
		action uint8
		ts     time.Time
	}

	execer interface {
		ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error)
	}

	querier interface {
		QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
		QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	}

	id = uuid.UUID
)
