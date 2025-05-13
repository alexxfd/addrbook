package kafka

import (
	"context"
	"sync"

	"tools/observability/metrics"
	"tools/observability/tracing"

	"github.com/IBM/sarama"
	"github.com/go-faster/errors"
)

// TODO addrbook: вкрячить метрику неудачных отправок
func NewProducer(hosts []string, opts ...Option) (*Producer, error) {
	cfg := sarama.NewConfig()
	for _, opt := range opts {
		opt(cfg)
	}

	cfg.Producer.Return.Successes, cfg.Producer.Return.Errors = true, true

	producer, err := sarama.NewAsyncProducer(hosts, cfg)
	if err != nil {
		return nil, err
	}

	res := &Producer{producer: producer}

	// TODO addrbook: ? сделать буферизированный канал input и отдельную горутину по перекидыванию из него в Input() (надо будет допилить закрытие) ?
	// TODO addrbook: ? сделать настраиваемым количество горутин-разгребателей ?
	res.wg.Add(1)
	go res.resultCycle()

	return res, nil
}

// Асинхронная отправка сообщений. Возвращает ошибку только, если контекст был отменён
// Для получения обратной связи необходимо указать callback
func (p *Producer) ProduceAsync(
	ctx context.Context,
	topic string,
	key []byte,
	headers map[string][]byte,
	data []byte,
	callback MessageProduceHandler,
) error {
	return tracing.SpanWrap(ctx, "kafka.produce_async", func(ctx context.Context) error {
		tracing.AddTagsToSpan(ctx, map[string]interface{}{"event.topic": topic})
		return p.produceAsync(ctx, topic, key, headers, data, callback)
	}, tracing.WithSpanKind(tracing.SpanKindProducer))
}

func (p *Producer) Produce(
	ctx context.Context,
	topic string,
	key []byte,
	headers map[string][]byte,
	data []byte,
) (partition int32, offset int64, err error) {
	err = tracing.SpanWrap(ctx, "kafka.produce_sync", func(ctx context.Context) (errProduce error) {
		tracing.AddTagsToSpan(ctx, map[string]interface{}{"event.topic": topic})

		defer func() {
			if errProduce == nil {
				attrs := map[string]interface{}{
					"partition": partition,
					"offset":    offset,
				}
				tracing.AddEventToSpan(ctx, "message produced", attrs)
			}
		}()

		resCh := make(chan result, 1)
		callback := func(msg *sarama.ProducerMessage, err error) {
			defer close(resCh)

			res := result{err: err}
			if msg != nil {
				res.partition, res.offset = msg.Partition, msg.Offset
			}

			resCh <- res
		}

		// Отправка сообщения
		if err := p.produceAsync(ctx, topic, key, headers, data, callback); err != nil {
			return errors.Wrap(err, "message produce")
		}

		// Чтение результата
		select {
		case <-ctx.Done():
			return errors.Wrap(ctx.Err(), "get message produce result")
		case res := <-resCh:
			partition, offset, errProduce = res.partition, res.offset, res.err
		}

		return
	}, tracing.WithSpanKind(tracing.SpanKindProducer))

	return
}

func (p *Producer) produceAsync(
	ctx context.Context,
	topic string,
	key []byte,
	headers map[string][]byte,
	data []byte,
	callback MessageProduceHandler,
) error {
	msg := prepareProducerMessage(ctx, topic, key, headers, data, callback)

	select {
	case <-ctx.Done():
		return ctx.Err()
	case p.producer.Input() <- msg:
	}

	return nil
}

func (p *Producer) resultCycle() {
	defer p.wg.Done()

	var (
		msg *sarama.ProducerMessage
		err error
	)

	successCh := p.producer.Successes()
	errorsCh := p.producer.Errors()

	for {
		select {
		case m, ok := <-successCh:
			if !ok {
				return
			}
			msg = m
		case res, ok := <-errorsCh:
			if !ok {
				return
			}
			msg, err = res.Msg, res.Err
		}

		metrics.HandleKafkaMessage(false, msg.Topic, err)
		p.handleProduced(msg, err)
	}
}

func (p *Producer) Close() error {
	defer p.wg.Wait()
	return p.producer.Close()
}

func (p *Producer) handleProduced(msg *sarama.ProducerMessage, err error) {
	if msg != nil {
		if handler, _ := msg.Metadata.(MessageProduceHandler); handler != nil {
			handler(msg, err)
		}
	}
}

type (
	Producer struct {
		producer sarama.AsyncProducer

		wg sync.WaitGroup
	}

	result struct {
		partition int32
		offset    int64
		err       error
	}
)
