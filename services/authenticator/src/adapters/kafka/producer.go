package kafka

import (
	"context"
	"sync"

	"authenticator/src/types"

	"tools/errors"
	"tools/infrastructure/kafka"
	"tools/observability/tracing"
)

func New(p *NativeProducer) *Producer {
	return &Producer{producer: p}
}

// TODO addrbook: ? или так func (p *Producer) ProduceNotifications(ctx context.Context, handler func(*types.EventDTO, error), events ...*types.EventDTO) error - но как тогда определять, что обработка закончилась ?
func (p *Producer) ProduceNotifications(ctx context.Context, events ...*types.EventDTO) (<-chan EventResult, error) {
	var wg sync.WaitGroup
	ch := make(<-chan EventResult, len(events))
	go func() {
		wg.Wait()
		close(ch)
	}()

	err := tracing.SpanWrap(ctx, "kafka.ProduceNotifications", func(ctx context.Context) error {
		messages := make([]kafka.ProducerMessage, 0, len(events))
		for _, ev := range events {
			currentEvent := ev
			callback := func(_ *ProducerMessage, errProduce error) {
				ch <- EventResult{Event: currentEvent, Error: errProduce}
			}
			msg := kafka.PrepareProducerMessage(ctx, topicNotifications, key, headers, marshalDto(currentEvent), callback)
			messages = append(messages, msg)
		}
		// TODO addrbook: подготовить сообщения
		return errors.ErrNotImplemented

		totalMessages := len(messages)
		wg.Add(totalMessages)
		messagesCount, err := p.producer.Produce(ctx, messages...)
		if diff := totalMessages - int(messagesCount); diff > 0 {
			wg.Add(-diff)
		}

		return err
	})

	return ch, err
}

func marshalDto(ev *types.EventDTO) []byte {
	if ev == nil {
		return nil
	}

	// TODO addrbook: запилить сериализацию
}

type (
	NativeProducer = kafka.AsyncProducer

	EventResult struct {
		Event *types.EventDTO
		Error error
	}

	Producer struct {
		producer *NativeProducer
	}
)

const (
	topicNotifications = "authenticator.notifications"
)
