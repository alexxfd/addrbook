package simple

import (
	"context"
	"sync"

	"test_service/src/log"
	"test_service/src/observability/tracing"
	"test_service/src/types"
)

// TODO addrbook: выпилить
func New(
	db DatabaseAdatper,
	p MessageQueueProducer,
	c MessageQueueConsumer,
) *simpleWorker {
	if db == nil {
		log.Fatal("unable to initialize simple worker by nil database adapter")
	}
	if p == nil {
		log.Fatal("unable to initialize simple worker by nil message queue producer")
	}
	if c == nil {
		log.Fatal("unable to initialize simple worker by nil message queue consumer")
	}

	ctx, cancel := context.WithCancel(context.Background())
	res := &simpleWorker{
		dbAdapter:  db,
		mqProducer: p,
		mqConsumer: c,
		cancelRead: cancel,
	}

	res.wgRead.Add(1)
	go func(ctx context.Context) {
		defer res.wgRead.Done()

		consumeHandler := func(ctx context.Context, dto types.SimpleEventDTO) (consumed bool) {
			err := tracing.SpanWrap(ctx, "logic.Simple.Consume", func(ctx context.Context) error {
				action := "updated"
				if dto.NewlyCreated {
					action = "created"
				} else if dto.Payload == nil {
					action = "deleted"
				}

				data := "<null>"
				if dto.Payload != nil {
					data = string(dto.Payload)
				}

				tags := map[string]interface{}{
					"event.id":            dto.ID,
					"event.newly_created": dto.NewlyCreated,
					"event.payload":       data,
				}
				tracing.AddTagsToSpan(ctx, tags)
				log.Infof("data with ID=%d was %s by %s", dto.ID, action, data)

				return nil
			}, tracing.WithSpanKind(tracing.SpanKindConsumer))

			return err == nil
		}

		log.Info("Message queue consume starting...")
		c.ConsumeSimpleEvent(ctx, consumeHandler)
	}(ctx)

	return res
}

func (w *simpleWorker) Close() error {
	w.cancelRead()
	w.wgRead.Wait()
	return nil
}

func (w *simpleWorker) Read(ctx context.Context, id uint64) (res *types.SimpleEntityDTO, err error) {
	err = tracing.SpanWrap(ctx, "logic.Simple.Read", func(ctx context.Context) (e error) {
		tracing.AddTagsToSpan(ctx, map[string]interface{}{"entity.id": id})
		res, e = w.dbAdapter.ReadSimpleEvent(ctx, id)
		return
	})
	return
}

func (w *simpleWorker) Write(ctx context.Context, dto *types.SimpleEntityDTO) error {
	return tracing.SpanWrap(ctx, "logic.Simple.Write", func(ctx context.Context) error {
		tracing.AddTagsToSpan(ctx, map[string]interface{}{"entity.id": dto.ID})
		if err := w.dbAdapter.WriteSimpleEvent(ctx, dto); err != nil {
			return err
		}

		var ev types.SimpleEventDTO
		ev.NewlyCreated, ev.SimpleEntityDTO = true, *dto
		if err := w.mqProducer.ProduceSimpleEvent(ctx, ev); err != nil {
			log.Errorf("unable to write data-creation event in kafka due to: %s", err.Error())
			tracing.AddErrorToSpan(ctx, err, map[string]interface{}{"what": "event producing to kafka"})
		}

		return nil
	})
}

func (w *simpleWorker) Update(ctx context.Context, dto *types.SimpleEntityDTO) error {
	return tracing.SpanWrap(ctx, "logic.Simple.Update", func(ctx context.Context) error {
		tracing.AddTagsToSpan(ctx, map[string]interface{}{"entity.id": dto.ID})
		if err := w.dbAdapter.UpdateSimpleEvent(ctx, dto); err != nil {
			return err
		}

		var ev types.SimpleEventDTO
		ev.SimpleEntityDTO = *dto
		if err := w.mqProducer.ProduceSimpleEvent(ctx, ev); err != nil {
			log.Errorf("unable to write data-update event in kafka due to: %s", err.Error())
			tracing.AddErrorToSpan(ctx, err, map[string]interface{}{"what": "event producing to kafka"})
		}

		return nil
	})
}

func (w *simpleWorker) Delete(ctx context.Context, id uint64) error {
	return tracing.SpanWrap(ctx, "logic.Simple.Delete", func(ctx context.Context) error {
		tracing.AddTagsToSpan(ctx, map[string]interface{}{"entity.id": id})
		if err := w.dbAdapter.DeleteSimpleEvent(ctx, id); err != nil {
			return err
		}

		var ev types.SimpleEventDTO
		ev.ID = id
		if err := w.mqProducer.ProduceSimpleEvent(ctx, ev); err != nil {
			log.Errorf("unable to write data-delete event in kafka due to: %s", err.Error())
			tracing.AddErrorToSpan(ctx, err, map[string]interface{}{"what": "event producing to kafka"})
		}

		return nil
	})
}

type (
	DatabaseAdatper interface {
		ReadSimpleEvent(ctx context.Context, id uint64) (*types.SimpleEntityDTO, error)
		WriteSimpleEvent(ctx context.Context, dto *types.SimpleEntityDTO) error
		UpdateSimpleEvent(ctx context.Context, dto *types.SimpleEntityDTO) error
		DeleteSimpleEvent(ctx context.Context, id uint64) error
	}

	MessageQueueProducer interface {
		ProduceSimpleEvent(context.Context, types.SimpleEventDTO) error
	}

	MessageQueueConsumer interface {
		ConsumeSimpleEvent(context.Context, func(context.Context, types.SimpleEventDTO) bool)
	}

	simpleWorker struct {
		dbAdapter  DatabaseAdatper
		mqProducer MessageQueueProducer
		mqConsumer MessageQueueConsumer

		cancelRead context.CancelFunc
		wgRead     sync.WaitGroup
	}
)
