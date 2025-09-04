package scylladb

import (
	"strings"

	"tools/errors"
	"tools/infrastructure/utils"

	"github.com/gocql/gocql"
)

func GetPlaceholdersString(num int) string {
	if num > 0 {
		return strings.Repeat(", ?", num)[2:]
	}

	return ""
}

func HandleAndCloseQueryResult(
	iter *gocql.Iter,
	handler func(columns []string, scanner utils.RowScanner) error,
) (err error) {
	if iter == nil {
		return errors.Wrap(errors.ErrInternalError, "query iterator cannot be nil")
	}

	defer func() {
		if errClose := iter.Close(); err == nil {
			err = ConvertError(errClose)
		}
	}()

	columns := iter.Columns()
	colNames := make([]string, 0, len(columns))
	for _, col := range columns {
		colNames = append(colNames, col.Name)
	}

	scanner := iter.Scanner()
	for scanner.Next() {
		if err := handler(colNames, scanner); err != nil {
			return err
		}
	}

	// Check for errors from iterating over rows.
	if errIter := scanner.Err(); errIter != nil {
		return errors.Wrap(ConvertError(errIter), "db rows iteration error")
	}

	return nil
}

func HandleQueryResultWithScan[T any](iter *gocql.Iter) ([]T, error) {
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

	err := HandleAndCloseQueryResult(iter, handler)
	return res, err
}
