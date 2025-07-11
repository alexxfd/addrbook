package types

import (
	"time"

	"tools/errors"
	"tools/types"
)

type (
	EventDTO struct {
		// TODO addrbook: ? выпилить ?
		Number    uint64
		EventID   types.UUID
		UserLogin string
		ContactID types.UUID
		Action    action
		Ts        time.Time
	}

	action uint8
)

func (a action) ToUint() uint8 {
	return uint8(a)
}

func (a action) String() string {
	switch a {
	case actionUnknown:
		return "unknown"
	case ActionUserCreated:
		return "user_created"
	case ActionUserDeleted:
		return "user_deleted"
	case ActionUserLogin:
		return "user_login"
	case ActionUserLogout:
		return "user_logout"
	case ActionContactCreated:
		return "contact_created"
	case ActionContactDeleted:
		return "contact_deleted"
	case ActionContactUpdated:
		return "contact_updated"
	}

	return ""
}

func (a *action) FromUint(v uint8) (err error) {
	switch actionNum := action(v); actionNum {
	case ActionUserCreated,
		ActionUserDeleted,
		ActionUserLogin,
		ActionUserLogout,
		ActionContactCreated,
		ActionContactDeleted,
		ActionContactUpdated:
		*a = actionNum
	default:
		err = errors.ErrInvalidArgument
	}

	return
}

const (
	actionUnknown action = iota
	ActionUserCreated
	ActionUserDeleted
	ActionUserLogin
	ActionUserLogout
	ActionContactCreated
	ActionContactDeleted
	ActionContactUpdated
)
