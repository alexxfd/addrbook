package postgresql

import (
	"database/sql"

	"tools/errors"
	"tools/infrastructure/utils"
)

func HandleAndCloseQueryResult(
	rows *sql.Rows,
	errQuery error,
	handler func(columns []string, scanner utils.RowScanner) error,
) (err error) {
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

func HandleQueryResultWithScan[T any](rows *sql.Rows, err error) ([]T, error) {
	var res []T

	handler := func(columns []string, scanner utils.RowScanner) error {
		var scannedValue T

		switch argsToScan, err := utils.GetArgsToScan(columns, &scannedValue); err {
		case nil:
			if errScan := scanner.Scan(argsToScan...); errScan == nil {
				res = append(res, scannedValue)
			} else {
				return errors.Wrapf(errors.ErrInternalError, "db row scan error: %s", errScan.Error())
			}
		default:
			return err
		}

		return nil
	}

	err = HandleAndCloseQueryResult(rows, err, handler)
	return res, err
}
