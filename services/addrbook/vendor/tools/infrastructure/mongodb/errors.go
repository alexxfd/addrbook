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
	switch errors.Cause(err) {
	case mongo.ErrNoDocuments:
		errCause = errors.ErrNotFound
	case mongo.ErrNilDocument, mongo.ErrNotSlice:
		errCause = errors.ErrInvalidArgument
	// TODO addrbook: допилить другие типы ошибок
	default:
		return err
	}

	return errors.Wrap(errCause, err.Error())
}
