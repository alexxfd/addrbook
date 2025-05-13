package postgresql

import (
	"database/sql"
	"reflect"

	"tools/errors"
)

func HandleAndCloseQueryResult(rows *sql.Rows, errQuery error, handler func(columns []string, scanner RowScanner) error) (err error) {
	if rows != nil {
		defer func() {
			if errClose := rows.Close(); err == nil {
				err = ConvertPgError(errClose)
			}
		}()
	}
	if errQuery != nil {
		return errQuery
	}

	columns, err := rows.Columns()
	if err != nil {
		return errors.Wrapf(errors.ErrInternalError, "retrieving sql table column names: %s", err.Error())
	}

	for rows.Next() {
		if err := handler(columns, rows); err != nil {
			return err
		}
	}

	// Check for errors from iterating over rows.
	if errRows := rows.Err(); errRows != nil {
		return errors.Wrap(ConvertPgError(errRows), "db rows iteration error")
	}

	return nil
}

func HandleQueryResultWithScan[T any](rows *sql.Rows, err error, output *[]T) error {
	handler := func(columns []string, scanner RowScanner) error {
		var scannedValue T

		switch argsToScan, err := getArgsToScan(columns, &scannedValue); err {
		case nil:
			if errScan := scanner.Scan(argsToScan...); errScan == nil {
				*output = append(*output, scannedValue)
			} else {
				return errors.Wrapf(errors.ErrInternalError, "db row scan error: %s", errScan.Error())
			}
		default:
			return err
		}

		return nil
	}

	return HandleAndCloseQueryResult(rows, err, handler)
}

func getArgsToScan(columns []string, val interface{}) ([]interface{}, error) {
	var argsMap map[string]interface{}

	if mapper, ok := val.(GetArgsMapper); ok {
		argsMap = mapper.GetArgsMap()
	} else if m, ok := getArgsMap(val); ok {
		argsMap = m
	} else {
		return nil, errors.Wrapf(errors.ErrInternalError, "unable to reflect type %T", val)
	}

	res := make([]interface{}, 0, len(columns))
	for _, colName := range columns {
		if arg, ok := argsMap[colName]; ok {
			res = append(res, arg)
		} else {
			return nil, errors.Wrap(errUnknownColumn, colName)
		}
	}

	return res, nil
}

func getArgsMap(v interface{}) (map[string]interface{}, bool) {
	valPtr := reflect.ValueOf(v)
	if valPtr.Kind() != reflect.Pointer {
		return nil, false
	}

	val := reflect.Indirect(valPtr)
	if val.Kind() != reflect.Struct {
		return nil, false
	}

	structFields := reflect.VisibleFields(val.Type())
	res := make(map[string]interface{}, len(structFields))
	for _, structField := range structFields {
		if !structField.IsExported() {
			continue
		}

		field := val.FieldByName(structField.Name)

		fieldName := structField.Name
		if tagDb := structField.Tag.Get(tagNameDb); tagDb != "" {
			if fieldName = tagDb; fieldName == "-" {
				continue
			}
		}

		res[fieldName] = field.Addr().Interface()
	}

	return res, true
}

var (
	ErrMultipleRows  = errors.Wrap(errors.ErrInternalError, "multiple rows, but only one expected")
	errUnknownColumn = errors.Wrap(errors.ErrInternalError, "unknown table column")
)

type (
	RowScanner interface {
		Scan(dest ...interface{}) error
	}

	// TODO addrbook: ? оно нам надо ?
	GetArgsMapper interface {
		GetArgsMap() map[string]interface{}
	}
)

const (
	tagNameDb = "db"
)
