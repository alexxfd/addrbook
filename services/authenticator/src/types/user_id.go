package types

import (
	"tools/errors"

	"github.com/google/uuid"
)

func (id UserID) Bytes() []byte {
	return id[:]
}

func (id UserID) String() string {
	return uuid.UUID(id).String()
}

func (id *UserID) FromBytes(b []byte) error {
	if u, err := uuid.FromBytes(b); err == nil {
		*id = UserID(u)
		return nil
	}

	return errors.ErrInvalidArgument
}

func (id *UserID) FromString(s string) error {
	val, err := uuid.Parse(s)
	if err != nil {
		return err
	}

	*id = UserID(val)
	return nil
}

type (
	UserID uuid.UUID
)
