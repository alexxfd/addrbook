package notifier

import (
	"context"
	"time"

	"authenticator/src/types"

	"tools/errors"
	"tools/observability/tracing"
)

func New(h EventHandler, p Producer) *Notifier {
	return &Notifier{handler: h, producer: p}
}

// TODO addrbook: заиспользовать AddEventToSpan в составных операциях (если они будут)
func (n Notifier) RunNotificationsHandlerCycle(ctx context.Context) {
	const (
		// TODO addrbook: вынести в конфиг
		timeout  = time.Second
		interval = 30 * timeout
	)

	eventHandler := func(ctx context.Context, ev types.EventDTO) (wasHandled bool) {
		if err := n.producer.Produce(ctx, ev); err != nil {
			// TODO addrbook: ? накрутить метрики ?
			log.Errorf("Unable to produce event due to %s", err.Error())
			return false
		}

		return true
	}

	for ctx.Err() == nil {
		ctxSingle, cancel := context.WithTimeout(ctx, timeout)
		handled, err := n.handler.HandleEvent(ctxSingle, eventHandler)
		if err != nil {
			// TODO addrbook: ? накрутить метрики ?
			log.Errorf("Event handle failed due to %s", err.Error())
		}

		cancel()

		if !handled {
			// Событие не было обработано (из-за ошибки или просто нечего - выжидаем)
			time.Sleep(interval)
		}
	}
}

type (
	Notifier struct {
		handler  EventHandler
		producer Producer

		// TODO addrbook: выставить таймаут операции и интервал между
	}

	EventHandler interface {
		HandleEvents(context.Context, func(context.Context, types.EventDTO) (isHandled bool)) (handled bool, err error)
	}

	// TODO addrbook: ? убрать отсюда очередь, а в RunNotificationsHandlerCycle передавать обработчик ?
	Producer interface {
		ProduceEvent(context.Context, types.EventDTO) error
	}
)
