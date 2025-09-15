package types

import (
	"tools/types"
)

type (
	ContactID = types.UUID

	ContactDTO struct {
		FirstName    string
		LastName     string
		MiddleName   string
		PhoneNumbers []PhoneDTO
		Address      string
	}

	PhoneDTO struct {
		Tag    string
		Number string
	}
)
