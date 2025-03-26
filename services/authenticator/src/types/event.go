package types

type (
	EventDTO struct {
		// TODO addrbook: продумать уникальный ID события (UUID, либо монотонно возрастающий счётчик)
		UserID UserID
		Action userAction
	}

	userAction uint8
)

const (
	UserActionUnknown userAction = iota
	UserActionCreated userAction
	UserActionEdited  userAction
	UserActionDeleted userAction
)
