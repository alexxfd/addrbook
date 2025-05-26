package types

import (
	"time"

	"tools/errors"
	"tools/types"

	"github.com/google/uuid"
)

func (t Token) String() string {
	return string(t)
}

type (
	EventDTO struct {
		Number    uint64
		EventId   types.UUID
		UserLogin string
		ContactId types.UUID
		Action    action
		Ts        time.Time
	}

	Token string

	UserID = uuid.UUID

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
	case ActionUserEdited:
		return "user_edited"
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
		ActionUserEdited,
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
	ActionUserEdited
	ActionUserDeleted
	ActionUserLogin
	ActionUserLogout
	ActionContactCreated
	ActionContactDeleted
	ActionContactUpdated
)
