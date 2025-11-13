package mongodb

import (
	"time"

	"tools/types"
)

// TODO addrbook: ? сделать типы неэкспортируемыми ?
type (
	UserContacts struct {
		Login string `bson:"_id"`

		Contacts map[ContactID]Contact `bson:"contacts"`

		Events map[EventID]Event `bson:"events"`

		LastNotifyCheckTs time.Time `bson:"last_notify_check_ts"`
	}

	Contact struct {
		FirstName  string `bson:"first_name"`
		LastName   string `bson:"last_name"`
		MiddleName string `bson:"middle_name"`
		Address    string `bson:"address"`

		PhoneNumbers []PhoneNumber `bson:"phone_numbers"`
	}

	PhoneNumber struct {
		Tag    string `bson:"tag"`
		Number string `bson:"number"`
	}

	Event struct {
		Login     string    `bson:"login"`
		EventID   EventID   `bson:"event_id"`
		ContactID ContactID `bson:"contact_id"`
		Action    uint8     `bson:"action_code"`
		Ts        time.Time `bson:"ts"`
	}

	EventID   = types.UUID
	ContactID = types.UUID
)

const (
	actionCodeUnknown uint8 = iota
	ActionCodeContactCreated
	ActionCodeContactDeleted
	ActionCodeContactUpdated
)
