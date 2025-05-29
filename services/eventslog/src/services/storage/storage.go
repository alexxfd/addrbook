package storage

import (
	"context"

	"eventslog/src/types"

	"tools/errors"
	"tools/observability/tracing"

	// "github.com/scylladb/gocqlx/v3"
)

func New(db DatabaseAdapter) *Storage {
	return &Storage{db: db}
}

func (s Storage) StoreEvent(ctx context.Context, ev *types.EventDTO) error {
	return tracing.SpanWrap(ctx, "storage.StoreEvent", func(ctx context.Context) error {
		if ev == nil {
			return errors.Wrap(errors.ErrInvalidArgument)
		}

		// TODO addrbook: запилить + накинуто в спан инфы о запросе
		return errors.ErrNotImplemented
	})
}

func (s Storage) GetEventsLog(ctx context.Context, firstEventNum, eventsCount uint64) ([]types.EventDTO, error) {
	var list []types.EventDTO
	err := tracing.SpanWrap(ctx, "storage.GetEventsLog", func(ctx context.Context) error {
		attributes := map[string]interface{}{
			"first_event_number": firstEventNum,
			"events_count": eventsCount,
		}
		tracing.AddEventToSpan(ctx, "incoming request", attributes)
		// TODO addrbook: запилить + накинуто в спан инфы о запросе
		return errors.ErrNotImplemented
	})
	return list, err
}

type (
	Storage struct {
		db DatabaseAdapter
	}

	DatabaseAdapter interface{}
)
