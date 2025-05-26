package types

import (
	"time"

	"tools/errors"
	"tools/types"
)

type (
	EventDTOWithError struct {
		Event *EventDTO
		Error error
	}

	EventDTO struct {
		Number uint64
		Id     types.UUID
		Login  string
		Action userAction
		Ts     time.Time
	}

	userAction uint8
)

func (a userAction) ToUint() uint8 {
	return uint8(a)
}

func (a userAction) String() string {
	switch a {
	case userActionUnknown:
		return "unknown"
	case UserActionCreated:
		return "created"
	case UserActionEdited:
		return "edited"
	case UserActionDeleted:
		return "deleted"
	case UserActionLogin:
		return "login"
	case UserActionLogout:
		return "logout"
	}

	return ""
}

func (a *userAction) FromUint(v uint8) (err error) {
	switch action := userAction(v); action {
	case UserActionCreated,
		UserActionEdited,
		UserActionDeleted,
		UserActionLogin,
		UserActionLogout:
		*a = action
	default:
		err = errors.ErrInvalidArgument
	}

	return
}

const (
	userActionUnknown userAction = iota
	UserActionCreated
	UserActionEdited
	UserActionDeleted
	UserActionLogin
	UserActionLogout
)
