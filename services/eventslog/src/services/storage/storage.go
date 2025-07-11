package storage

import (
	"context"
	"time"

	"eventslog/src/types"

	"tools/errors"
	"tools/observability/tracing"
)

func New(db DatabaseAdapter) *Storage {
	return &Storage{db: db}
}

func (s Storage) StoreEvent(ctx context.Context, ev *types.EventDTO) error {
	return tracing.SpanWrap(ctx, "storage.StoreEvent", func(ctx context.Context) error {
		if ev == nil {
			return errors.Wrap(errors.ErrInternalError, "nil event")
		}

		attributes := map[string]interface{}{
			"event.id":     ev.EventID,
			"event.ts":     ev.Ts,
			"event.action": ev.Action,
			"user.login":   ev.UserLogin,
		}
		tracing.AddEventToSpan(ctx, "new event", attributes)
		return s.db.StoreEvent(ctx, ev)
	})
}

func (s Storage) GetEventsLog(
	ctx context.Context,
	login string,
	firstEventTs *time.Time,
	eventsCount uint64,
) ([]types.EventDTO, error) {
	var list []types.EventDTO

	err := tracing.SpanWrap(ctx, "storage.GetEventsLog", func(ctx context.Context) (err error) {
		attributes := map[string]interface{}{
			"login":          login,
			"first_event_ts": "<nil>",
			"events_count":   eventsCount,
		}
		if firstEventTs != nil {
			attributes["first_event_ts"] = firstEventTs
		}

		tracing.AddEventToSpan(ctx, "incoming request", attributes)

		list, err = s.db.GetEventsLog(ctx, login, firstEventTs, eventsCount)
		return err
	})

	return list, err
}

type (
	Storage struct {
		db DatabaseAdapter
	}

	DatabaseAdapter interface {
		StoreEvent(ctx context.Context, ev *types.EventDTO) error
		GetEventsLog(ctx context.Context, login string, firstEventTs *time.Time, eventsCount uint64) ([]types.EventDTO, error)
	}
)
