package notifier

import (
	"context"
	"time"

	"authenticator/src/types"

	"tools/errors"
	"tools/observability/tracing"
)

func New(handler EventHandler, producer Producer, period, timeout time.Duration, eventsLimit uint64) *Notifier {
	if period == 0 {
		period = defaultPeriod
	}
	if timeout == 0 {
		timeout = defaultTieout
	}

	return &Notifier{
		handler:     handler,
		producer:    producer,
		period:      period,
		timeout:     timeout,
		eventsLimit: eventsLimit,
	}
}

// TODO addrbook: заиспользовать AddEventToSpan в составных операциях (если они будут)
func (n Notifier) RunNotificationsHandlerCycle(ctx context.Context) {
	eventHandler := func(ctx context.Context, ev *types.EventDTO) bool {
		if err := n.producer.Produce(ctx, ev); err != nil {
			log.Errorf("notification produce error: %s", err.Error())
			return false
		}

		return true
	}

	for ctx.Err() == nil {
		ctxSingle, cancel := ctx, func() {}
		if n.timeout > 0 {
			ctxSingle, cancel = context.WithTimeout(ctx, timeout)
		}

		eventsHandled = 0
		if err := n.handler.HandleEvents(ctxSingle, eventsHandler, n.eventsLimit); err != nil {
			// TODO addrbook: ? накрутить метрики ?
			log.Errorf("Event handle failed due to %s", err.Error())
		}

		cancel()
		time.Sleep(n.period)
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
		HandleEvents(ctx context.Context, handler func(context.Context, types.EventDTO) bool, limit uint64) (handled bool, err error)
	}

	Producer interface {
		ProduceEvent(context.Context, types.EventDTO) error
	}
)

const (
	defaultTimeout = time.Second
	defaultPeriod  = 30 * timeout
)
