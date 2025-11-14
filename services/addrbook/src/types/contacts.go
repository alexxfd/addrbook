package types

import (
	"tools/types"
)

func NewContactID() ContactID {
	return ContactID(types.NewUUID())
}

type (
	ContactID types.UUID

	Contact struct {
		FirstName  string
		LastName   string
		MiddleName string
		Address    string
		Phones     []PhoneNumber
	}

	PhoneNumber struct {
		Tag    string
		Number string
	}
)
