package types

import (
	"tools/types"
)

type (
	ContactID = types.UUID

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
