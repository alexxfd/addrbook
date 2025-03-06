package types

import (
	"github.com/google/uuid"
)

func (t Token) String() string {
	return string(t)
}

type (
	Token string

	UserID = uuid.UUID
)
