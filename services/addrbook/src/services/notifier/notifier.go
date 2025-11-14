package notifier

import (
	"context"
	"sync"
	"time"

	"addrbook/src/types"

	"tools/errors"
	"tools/log"
	"tools/observability/tracing"
)

func New(db Database, producer Producer, period, timeout time.Duration) *Notifier {
	if period == 0 {
		period = defaultPeriod
	}
	if timeout == 0 {
		timeout = defaultTimeout
	}

	return &Notifier{
		db:       db,
		producer: producer,
		period:   period,
		timeout:  timeout,
	}
}

func (n Notifier) RunNotificationsHandlerCycle(ctx context.Context) {
	ticker := time.NewTicker(n.period)
	defer ticker.Stop()

	var wg sync.WaitGroup
	defer wg.Wait()

	wg.Add(1)
	go func(ctx context.Context) {
		defer wg.Done()
		n.eventsDeleteCycle(ctx)
	}(ctx)

	for {
		tracing.SpanWrap(
			ctx,
			"notifier.NotificationsHandlerReadCycleIteration",
			func(ctx context.Context) error {
				if n.timeout > 0 {
					ctxSingle, cancel := context.WithTimeout(ctx, n.timeout)
					defer cancel()
					ctx = ctxSingle
				}

				events, err := n.db.GetEvents(ctx, n.period/2)
				if err != nil {
					// TODO addrbook: ? накрутить метрики ?
					log.Errorf("Event handle failed due to %s", err.Error())
					return errors.Wrap(err, "event handle")
				}

				ch := n.producer.WriteChan()
				for i := range events {
					ch <- &events[i]
				}

				return nil
			},
			tracing.WithNewRoot(),
		)

		select {
		case <-ctx.Done():
			break
		case <-ticker.C:
		}
	}
}

func (n *Notifier) eventsDeleteCycle(ctx context.Context) {
	var (
		ch  = n.producer.ReadChan()
		run = true
	)

	for run {
		tracing.SpanWrap(
			ctx,
			"notifier.NotificationsHandlerDeleteCycleIteration",
			func(ctx context.Context) error {
				var (
					ev  *types.EventDTO
					err error
				)

				select {
				case res, ok := <-ch:
					if !ok {
						run = false
						return nil
					}

					ev, err = res.Result()

				case <-ctx.Done():
					run = false
					return nil
				}

				attrs := map[string]any{
					"event.id":         ev.EventID,
					"event.contact_id": ev.ContactID,
					"event.action":     ev.Action,
					"event.login":      ev.Login,
					"event.ts":         ev.Ts,
				}
				tracing.AddEventToSpan(ctx, "produced event", attrs)
				if err != nil {
					return errors.Wrap(err, "event produce")
				}

				err = n.db.DeleteEvent(ctx, ev.EventID)
				return errors.Wrap(err, "event delete from DB")
			},
			tracing.WithNewRoot(),
		)
	}
}

type (
	Notifier struct {
		db       Database
		producer Producer
		period   time.Duration
		timeout  time.Duration
	}

	Database interface {
		GetEvents(ctx context.Context, tsOffset time.Duration) ([]types.EventDTO, error)
		DeleteEvent(ctx context.Context, id types.EventID) error
	}

	Producer interface {
		WriteChan() chan<- *types.EventDTO
		ReadChan() <-chan interface {
			Result() (*types.EventDTO, error)
		}
	}
)

const (
	defaultTimeout = time.Second
	defaultPeriod  = 30 * defaultTimeout
)
