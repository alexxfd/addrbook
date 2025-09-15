package grpc

import (
	"tools/errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func ErrorFromGrpc(err error) error {
	if err == nil {
		return nil
	}

	code := codes.Unknown
	if status, ok := status.FromError(err); ok {
		code = status.Code()
	}

	switch code {
	case codes.Canceled, codes.DeadlineExceeded, codes.Aborted:
		return errors.Wrap(errors.ErrAborted, err.Error())
	case codes.InvalidArgument:
		return errors.Wrap(errors.ErrInvalidArgument, err.Error())
	case codes.NotFound:
		return errors.Wrap(errors.ErrNotFound, err.Error())
	case codes.AlreadyExists:
		return errors.Wrap(errors.ErrAlreadyExists, err.Error())
	case codes.PermissionDenied:
		return errors.Wrap(errors.ErrAccessDenied, err.Error())
	case codes.Internal:
		return errors.Wrap(errors.ErrInternalError, err.Error())
	case codes.Unimplemented:
		return errors.Wrap(errors.ErrNotImplemented, err.Error())
	case codes.Unauthenticated:
		return errors.Wrap(errors.ErrUnauthenticated, err.Error())
	}

	return err
}

func ErrorToGrpc(err error) error {
	if err == nil {
		return nil
	}

	code := codes.Unknown
	switch errors.Cause(err) {
	case errors.ErrInvalidArgument:
		code = codes.InvalidArgument
	case errors.ErrNotImplemented:
		code = codes.Unimplemented
	case errors.ErrAlreadyExists:
		code = codes.AlreadyExists
	case errors.ErrNotFound:
		code = codes.NotFound
	case errors.ErrInternalError:
		code = codes.Internal
	case errors.ErrUnauthenticated:
		code = codes.Unauthenticated
	case errors.ErrAccessDenied:
		code = codes.PermissionDenied
	case errors.ErrAborted:
		code = codes.Aborted
	}

	return status.Error(code, err.Error())
}
