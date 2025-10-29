package mongodb

import (
	"tools/errors"

	"go.mongodb.org/mongo-driver/v2/mongo"
)

func ConvertError(err error) error {
	if err == nil {
		return nil
	}

	var errCause error
	if mongo.IsDuplicateKeyError(err) {
		errCause = errors.ErrAlreadyExists
	} else if mongo.IsNetworkError(err) {
		// TODO addrbook: запилить нормально
		errCause = err
	} else if mongo.IsTimeout(err) {
		errCause = errors.ErrAborted
	} else {
		switch errors.Cause(err) {
		case mongo.ErrNoDocuments:
			errCause = errors.ErrNotFound
		case mongo.ErrNilDocument, mongo.ErrNotSlice:
			errCause = errors.ErrInvalidArgument
		// TODO addrbook: допилить другие типы ошибок
		default:
			return err
		}
	}

	return errors.Wrap(errCause, err.Error())
}
