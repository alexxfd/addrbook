package types

import (
	"time"

	"tools/errors"
	"tools/types"
)

func NewEventID() EventID {
	return EventID(types.NewUUID())
}

type (
	EventDTO struct {
		EventID   EventID
		ContactID ContactID
		Login     string
		Action    action
		Ts        time.Time
	}

	EventID types.UUID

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
