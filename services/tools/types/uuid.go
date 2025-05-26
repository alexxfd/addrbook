package types

import (
	"tools/errors"

	"github.com/google/uuid"
)

type (
	UUID = uuid.UUID
)

func ParseUUIDBytes(b []byte) (res UUID, err error) {
	if res, err = uuid.FromBytes(b); err != nil {
		err = errors.Wrap(errors.ErrInvalidArgument, "invalid UUID bytes")
	}

	return
}

func ParseUUIDString(s string) (res UUID, err error) {
	if res, err = uuid.Parse(s); err != nil {
		err = errors.Wrap(errors.ErrInvalidArgument, "invalid UUID string")
	}

	return
}
