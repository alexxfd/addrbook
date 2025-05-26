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
	// TODO addrbook: протестить
	JSON json.RawMessage
)
