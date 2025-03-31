package types

import (
	"time"

	"tools/errors"
)

type (
	EventDTO struct {
		// TODO addrbook: ? продумать уникальный ID события (UUID, либо монотонно возрастающий счётчик), либо Timestamp-а достаточно ?
		UserID UserID
		Action userAction
		Ts     time.Time
	}

	userAction uint8
)

func (a userAction) ToUint() uint8 {
	return uint8(a)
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
	UserActionCreated userAction = iota
	UserActionEdited  userAction = iota
	UserActionDeleted userAction = iota
	UserActionLogin   userAction = iota
	UserActionLogout  userAction = iota
)
