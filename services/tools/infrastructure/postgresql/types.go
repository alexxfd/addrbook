package postgresql

import (
	"database/sql/driver"
	"encoding/json"

	"tools/errors"
)

/*
TODO addrbook: заиспользовать в запросах

db.ExecContext(ctx, `
    delete from Invoice
    where
        TimeCreated < @end
        and TimeCreated >= @start;`,
    sql.Named("start", startTime),
    sql.Named("end", endTime),
)

var outArg string
_, err := db.ExecContext(ctx, "ProcName", sql.Named("Arg1", sql.Out{Dest: &outArg}))
*/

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
