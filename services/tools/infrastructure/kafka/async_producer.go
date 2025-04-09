package kafka

import (
	"context"
	"encoding"

	"test_service/src/observability/metrics"
	"test_service/src/observability/tracing"

	"github.com/IBM/sarama"
	"github.com/go-faster/errors"
)

func NewAsyncProducer(hosts []string) (*AsyncProducer, error) {
	var cfg sarama.Config
	// TODO: проинициализировать sarama.Config (https://pkg.go.dev/github.com/Shopify/sarama#Config)
	ap, err := sarama.NewAsyncProducer(hosts, &cfg)
	if err != nil {
		return nil, err
	}

	cfg.Producer.Return.Successes, cfg.Producer.Return.Errors = true, true
	go p.successesCycle()
	go p.errorssCycle()

	return &AsyncProducer{ap: ap}, nil
}

// Асинхронная отправка сообщений. Возвращает ошибку только, если контекст был отменён
// Для получения обратной связи необходимо настроить callback в сообщениях (ProducerMessageWithCallback)
func (p *AsyncProducer) Produce(
	ctx context.Context,
	msgs ...*sarama.ProducerMessage,
) (sendCount uint64, err error) {
	err = tracing.SpanWrap(ctx, "kafka.produce", func(ctx context.Context) error {
		// TODO addrbook: ? выставлять ?
		// tracing.AddTagsToSpan(ctx, map[string]interface{}{"event.topic": topic})
		// metrics.HandleKafkaMessage(false, topic)
		// if errProduce == nil {
		// 	attrs := map[string]interface{}{
		// 		"partition": partition,
		// 		"offset":    offset,
		// 	}
		// 	tracing.AddEventToSpan(ctx, "message produced", attrs)
		// }

		idHeader := getOperationIdHeader(ctx)
		input := p.ap.Input()

		for msg := range msgs {
			if idHeader != nil {
				msg.Headers = append(msg.Headers, *idHeader)
			}

			select {
			case <-ctx.Done():
				return ctx.Err()
			case input <- msg:
				sendCount++
			}
		}

		return nil
	}, tracing.WithSpanKind(tracing.SpanKindProducer))

	return
}

func (p *AsyncProducer) ProduceSync(
	ctx context.Context,
	msg *sarama.ProducerMessage,
) (partition int32, offset int64, err error) {
	err = tracing.SpanWrap(ctx, "kafka.produce_sync", func(ctx context.Context) (errProduce error) {
		tracing.AddTagsToSpan(ctx, map[string]interface{}{"event.topic": topic})
		metrics.HandleKafkaMessage(false, topic)

		defer func() {
			if p := recover(); p == nil {
				log.Errorf("panic: %w", p)
				panic(p)
			}

			if errProduce == nil {
				attrs := map[string]interface{}{
					"partition": partition,
					"offset":    offset,
				}
				tracing.AddEventToSpan(ctx, "message produced", attrs)
			}
		} ()

		resCh := make(chan result, 1)
		handler := func(msg *sarama.ProducerMessage, err error) {
			var res result

			if err == nil {
				res.partition, res.offset = msg.Partition, msg.Offset
			} else {
				res.err = err
			}

			resCh <- res
		}

		select {
		case <-ctx.Done():
			return errors.Wrap(ctx.Err(), "message produce")
		case p.ap.Input() <- producerMessageWithCallback(msg, handler):
		}

		select {
			case <-ctx.Done():
				return errors.Wrap(ctx.Err(), "get message produce result")
			case res := <- resCh:
				partition, offset, errProduce = res.partition, res.offset, res.err
		}

		return
	}, tracing.WithSpanKind(tracing.SpanKindProducer))

	return
}

func (p *AsyncProducer) successesCycle() {
	successCh := p.ap.Successes()
	for successMsg := range successCh {
		p.handleProduced(successMsg, nil)
	}
}

func (p *AsyncProducer) errorsCycle() {
	errCh := p.ap.Errors()
	for errResp := range errCh {
		p.handleProduced(errResp.Msg, errResp.Err)
	}
}

func (p *AsyncProducer) handleProduced(msg *sarama.ProducerMessage, err error) {
	if msg != nil {
		if handler, _ := msg.Metadata.(MessageProduceHandler); handler != nil {
			handler(msg, err)
		}
	}
}

func (p *AsyncProducer) Close() error {
	return p.ap.Close()
}

type (
	SyncProduceResult struct {
		Partition int32
		Offset int64
	}

	AsyncProducer struct {
		ap sarama.AsyncProducer
	}

	result struct {
		partition int32
		offset int64
		err error
	}
)
