package eventslog

import (
	"context"

	"gateway/src/types"

	"tools/log"
	"tools/observability/tracing"
)

func New(client EventslogClient) *impl {
	if client == nil {
		log.Fatal("eventslog client cannot be nil")
	}
	return &impl{client: client}
}

func (i impl) GetEventsLog(ctx context.Context, firstEventNum, eventsCount uint64) ([]types.EventDTO, error) {
	var res []types.EventDTO

	e := tracing.SpanWrap(ctx, "eventslog.GetEventsLog", func(ctx context.Context) error {
		var err error
		res, err = i.client.GetEventsLog(ctx, firstEventNum, eventsCount)
		return err
	})

	return res, e
}

type (
	EventslogClient interface {
		GetEventsLog(ctx context.Context, firstEventNum, eventsCount uint64) ([]types.EventDTO, error)
	}

	impl struct {
		client EventslogClient
	}
)
