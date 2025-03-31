package postgresql

import (
	"database/sql/driver"
	"encoding/json"

	"tools/errors"
)

func (p JSON) Value() (driver.Value, error) {
	return json.Marshal(p)
}

func (p *JSON) Scan(src interface{}) error {
	if src == nil {
		*p = nil
		return nil
	}

	switch v := src.(type) {
	case []byte:
		return json.Unmarshal(v, p)
	case string:
		return json.Unmarshal([]byte(v), p)
	default:
		return errors.Newf("invalid data type: %T (string or []bytes expected)", src)
	}
}

type (
	// TODO addrbook: ? сделать шаблонизацию ?
	JSON json.RawMessage
)

/*
// TODO addrbook: убрать, либо заиспользовать
package postgresql

import (
	"database/sql"
	"strings"
	"time"

	"authenticator/src/types"

	"tools/errors"

	"github.com/google/uuid"
)

// TODO addrbook: вынести в tools
func getArgsValuesStrBynamedArgs(namedArds []sql.Named) (string, string) {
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
}

// TODO addrbook: описать интерфейсы в tools
func (n notification) GetNamedArgs() []sql.Named {
	return []sql.Named{{"id", n.id}, {"user_id", n.userID}, {"action", n.action}, {"ts", n.ts}}
}

func (n *notification) GetArgsToStore() map[string]interface{} {
	return map[string]interface{}{"id": &n.id, "user_id": &n.userID, "action": &n.action, "ts": &n.ts}
}

func (u user) GetNamedArgs() []sql.Named {
	return []sql.Named{{"id", u.id}, {"login", u.login}, {"password", u.password}}
}

func (u *user) GetArgsToStore() map[string]interface{} {
	return map[string]interface{}{"id": &u.id, "login": &u.login, "password": &u.password}
}

func newID() id {
	return uuid.New()
}

type (

	execer interface {
		ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error)
	}

	querier interface {
		QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	}

	id = uuid.UUID
)

*/
