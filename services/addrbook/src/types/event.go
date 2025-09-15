package types

import (
	"time"

	"tools/errors"
	"tools/types"
)

type (
	EventDTO struct {
		Number    uint64
		EventID   types.UUID
		ContactID types.UUID
		Login     string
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
	case ActionContactCreated,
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
	ActionContactCreated
	ActionContactDeleted
	ActionContactUpdated
)
