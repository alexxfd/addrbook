package postgresql

import (
	"database/sql"

	"tools/errors"
)

func HandleQuery(rows *sql.Rows, errQuery error, handler func(columns []string, scan RowScanner) error) error {
	if errQuery != nil {
		return errQuery
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return errors.Wrapf(errors.ErrInternalError, "retrieving sql table column names: %s", err.Error())
	}

	for rows.Next() {
		if err := handler(columns, rows); err != nil {
			return err
		}
		var scannedValue T

		argsToScan, err := getArgsToScan(columns, scannedValue.GetArgsMap())
		if err != nil {
			return err
		}

		if errScan := rows.Scan(argsToScan...); errScan != nil {
			return errors.Wrapf(errors.ErrInternalError, "db row scan error: %s", errScan.Error())
		}

		*output = append(*output, scannedValue)
	}

	// Check for errors from iterating over rows.
	if errRows := rows.Err(); errRows != nil {
		return errors.Wrap(ConvertPgError(errRows), "db rows iteration error")
	}

	return nil
}

func ScanRows[T GetArgsMapper](rows *sql.Rows, output *[]T) error {
	columns, err := rows.Columns()
	if err != nil {
		return errors.Wrapf(errors.ErrInternalError, "retrieving sql table column names: %s", err.Error())
	}

	for rows.Next() {
		var scannedValue T

		argsToScan, err := getArgsToScan(columns, scannedValue.GetArgsMap())
		if err != nil {
			return err
		}

		if errScan := rows.Scan(argsToScan...); errScan != nil {
			return errors.Wrapf(errors.ErrInternalError, "db row scan error: %s", errScan.Error())
		}

		*output = append(*output, scannedValue)
	}

	// Check for errors from iterating over rows.
	if errRows := rows.Err(); errRows != nil {
		return errors.Wrap(ConvertPgError(errRows), "db rows iteration error")
	}

	return nil
}

func getArgsToScan(columns []string, argsMap map[string]interface{}) ([]interface{}, error) {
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

var (
	ErrMultipleRows  = errors.Wrap(errors.ErrInternalError, "multiple rows, but only one expected")
	errUnknownColumn = errors.Wrap(errors.ErrInternalError, "unknown table column")
)

type (
	RowScanner interface {
		Scan(dest ...interface{}) error
	}
	GetArgsMapper interface {
		GetArgsMap() map[string]interface{}
	}
)
