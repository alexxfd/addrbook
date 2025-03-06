package errors

import (
	"errors"
	"fmt"

	errFast "github.com/go-faster/errors"
)

func New(msg string) error {
	return errors.New(msg)
}

func Newf(format string, a ...interface{}) error {
	return New(fmt.Sprintf(format, a...))
}

func Cause(err error) (errRes error) {
	for err != nil && err != errRes {
		errRes = err
		err = errors.Unwrap(err)
	}

	return
}

func Wrap(err error, message string) error {
	if err == nil {
		return nil
	}

	return errFast.Wrap(err, message)
}

func Wrapf(err error, format string, a ...interface{}) error {
	if err == nil {
		return nil
	}

	return errFast.Wrapf(err, format, a...)
}

func Is(err, target error) bool {
	return errFast.Is(err, target)
}

var (
	ErrInvalidArgument = New("invalid argument")
	ErrNotImplemented  = New("not implemented")
	ErrAlreadyExists   = New("already exists")
	ErrNotFound        = New("not found")
	ErrInternalError   = New("internal error")
	ErrUnauthenticated = New("unauthenticated")
	ErrAccessDenied    = New("access denied")
	ErrAborted         = New("operation was aborted")
)
