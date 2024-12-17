package types

import (
	"errors"
)

func ErrorCause(err error) error {
	for err != nil {
		if errUnwrapped := errors.Unwrap(err); errUnwrapped != nil {
			err = errUnwrapped
		} else {
			break
		}
	}

	return err
}

var (
	ErrInvalidArgument = errors.New("invalid argument")
	ErrNotImplemented  = errors.New("not implemented")
	ErrAlreadyExists   = errors.New("already exists")
	ErrNotFound        = errors.New("not found")
	ErrInternalError   = errors.New("internal error")
	ErrUnauthorized    = errors.New("unauthorized")
	ErrAccessDenied    = errors.New("access denied")
)
