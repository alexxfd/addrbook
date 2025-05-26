package notifier

import (
	"context"
	"time"

	"authenticator/src/types"

	"tools/errors"
	"tools/log"
	"tools/observability/tracing"
)

func New(handler EventHandler, producer Producer, period, timeout time.Duration, eventsLimit uint64) *Notifier {
	if period == 0 {
		period = defaultPeriod
	}
	if timeout == 0 {
		timeout = defaultTimeout
	}

	return &Notifier{
		handler:     handler,
		producer:    producer,
		period:      period,
		timeout:     timeout,
		eventsLimit: eventsLimit,
	}
}

func (n Notifier) RunNotificationsHandlerCycle(ctx context.Context) {
	eventsHandler := func(ctx context.Context, ev *types.EventDTO) bool {
		if err := n.producer.ProduceEvent(ctx, ev); err != nil {
			log.Errorf("notification produce error: %s", err.Error())
			return false
		}

		return true
	}

	ticker := time.NewTicker(n.period)
	defer ticker.Stop()

	for {
		tracing.SpanWrap(ctx, "notifier.NotificationsHandlerCycleIteration", func(ctx context.Context) error {
			if n.timeout > 0 {
				ctxSingle, cancel := context.WithTimeout(ctx, n.timeout)
				defer cancel()
				ctx = ctxSingle
			}

			if err := n.handler.HandleEvents(ctx, eventsHandler, n.eventsLimit); err != nil {
				// TODO addrbook: ? накрутить метрики ?
				log.Errorf("Event handle failed due to %s", err.Error())
				return errors.Wrap(err, "event handle")
			}

			return nil
		}, tracing.WithNewRoot())

		select {
		case <-ctx.Done():
			break
		case <-ticker.C:
		}
	}
}

type (
	Notifier struct {
		handler  EventHandler
		producer Producer

		period  time.Duration
		timeout time.Duration

		eventsLimit uint64
	}

	EventHandler interface {
		HandleEvents(ctx context.Context, handler func(context.Context, *types.EventDTO) bool, limit uint64) error
	}

	Producer interface {
		ProduceEvent(context.Context, *types.EventDTO) error
	}
)

const (
	defaultTimeout = time.Second
	defaultPeriod  = 30 * defaultTimeout
)
