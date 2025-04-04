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
	var eventsNumber uint64

	eventHandler := func(ctx context.Context, ev types.EventDTO) error {
		eventsNumber++

		if err := n.producer.Produce(ctx, ev); err != nil {
			// TODO addrbook: ? накрутить метрики ?
			err = errors.Wrap(err, "event produce")
			attrs := map[string]interface{}{
				"event.number": ev.Number,
				"event.id":     ev.Id,
				"event.login":  ev.Login,
				"event.Action": ev.Action.ToUint(),
				"event.ts":     ev.Ts.String(),
			}
			tracing.AddErrorToSpan(ctx, err, attrs)

			return err
		}

		return nil
	}

	for ctx.Err() == nil {
		ctxSingle, cancel := ctx, func() {}
		if n.timeout > 0 {
			ctxSingle, cancel = context.WithTimeout(ctx, timeout)
		}

		eventsNumber = 0
		if err := n.handler.HandleEvent(ctxSingle, eventHandler); err != nil {
			// TODO addrbook: ? накрутить метрики ?
			log.Errorf("Event handle failed due to %s", err.Error())
		}

		cancel()

		if eventsNumber > 0 && n.period > 0 {
			// Событие не было обработано (из-за ошибки или просто нечего - выжидаем)
			time.Sleep(n.period)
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
		HandleEvents(ctx context.Context, handler func(context.Context, types.EventDTO) error, limit uint64) (handled bool, err error)
	}

	// TODO addrbook: ? убрать отсюда очередь, а в RunNotificationsHandlerCycle передавать обработчик ?
	Producer interface {
		ProduceEvent(context.Context, types.EventDTO) error
	}
)

const (
	defaultTimeout = time.Second
	defaultPeriod  = 30 * timeout
)
