package utils

import (
	"reflect"
	"strings"

	"tools/errors"
)

func GetArgsToScan(columns []string, val interface{}) ([]interface{}, error) {
	var argsMap map[string]interface{}

	if mapper, ok := val.(GetArgsMapper); ok {
		argsMap = mapper.GetArgsMap()
	} else if m, ok := GetArgsMap(val); ok {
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

func GetArgsMap(v interface{}) (map[string]interface{}, bool) {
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

func GetNamesAndValuesFromArgsMap(args map[string]interface{}) (string, []interface{}) {
	names := make([]string, 0, len(args))
	values := make([]interface{}, 0, len(args))

	for argName, argValue := range args {
		names = append(names, argName)
		values = append(values, argValue)
	}

	return strings.Join(names, ", "), values
}

var (
	ErrMultipleRows  = errors.Wrap(errors.ErrInternalError, "multiple rows, but only one expected")
	errUnknownColumn = errors.Wrap(errors.ErrInternalError, "unknown table column")
)

type (
	RowScanner interface {
		Scan(dest ...interface{}) error
	}

	GetArgsMapper interface {
		GetArgsMap(excluded ...string) map[string]interface{}
	}
)

const (
	tagNameDb = "db"
)
