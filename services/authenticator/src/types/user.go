package types

import (
	"github.com/google/uuid"
)

func UserIDFromString(s string) (res UserID, err error) {
	err = res.UnmarshalText([]bytes(s))
	return
}

func NewUserID() UserID {
	return uuid.New()
}

type (
	UserDTO struct {
		ID    UserID
		Login string
	}

	UserID = uuid.UUID
)
