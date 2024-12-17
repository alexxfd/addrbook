package types

import (
	"encoding/json"
)

type (
	// Событие создания/изменения/удаления simple-сущности
	SimpleEventDTO struct {
		// Если true - сущность была создана
		NewlyCreated bool

		// Если Payload == nil, сущность была удалена
		SimpleEntityDTO
	}

	// Данные для хранения simple-сущности
	SimpleEntityDTO struct {
		ID uint64

		Payload json.RawMessage
	}
)
