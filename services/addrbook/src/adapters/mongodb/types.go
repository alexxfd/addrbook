package mongodb

import (
	"time"

	"tools/types"
)

type (
	userContacts struct {
		Login    string                `bson:"_id"`
		Contacts map[contactID]contact `bson:"contacts"`
	}

	contact struct {
		FirstName  string `bson:"first_name"`
		LastName   string `bson:"last_name"`
		MiddleName string `bson:"middle_name"`
		Address    string `bson:"address"`

		PhoneNumbers []phoneNumber `bson:"phone_numbers"`
	}

	phoneNumber struct {
		Tag    string `bson:"tag"`
		Number string `bson:"number"`
	}

	event struct {
		EventID   eventID   `bson:"_id"`
		Login     string    `bson:"login"`
		ContactID contactID `bson:"contact_id"`
		Action    uint8     `bson:"action_code"`
		Ts        time.Time `bson:"ts"`

		LastCheckTsNanosec int64 `bson:"last_check_ts_nanosec"`
	}

	eventID   = types.UUID
	contactID = types.UUID
)

const (
	actionCodeUnknown uint8 = iota
	ActionCodeContactCreated
	ActionCodeContactDeleted
	ActionCodeContactUpdated
)
