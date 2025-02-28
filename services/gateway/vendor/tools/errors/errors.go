package errors

import (
	"errors"
)

func ErrorCause(err error) (errRes error) {
	for err != nil && err != errRes {
		errRes = err
		err = errors.Unwrap(err)
	}

	return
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
