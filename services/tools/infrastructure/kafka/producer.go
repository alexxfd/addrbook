package kafka

import (
	"context"
	"encoding"

	"test_service/src/observability/metrics"
	"test_service/src/observability/tracing"

	"github.com/IBM/sarama"
	"github.com/go-faster/errors"
)

func NewProducer(hosts []string) (*Producer, error) {
	// TODO: ? проинициализировать sarama.Config и передать вместо nil-а (https://pkg.go.dev/github.com/Shopify/sarama#Config) ?
	sp, err := sarama.NewSyncProducer(hosts, nil)
	if err != nil {
		return nil, err
	}

	return &Producer{sp: sp}, nil
}

// TODO addrbook: ? заиспользовать SendMessages (сообщения могут отправляться не по порядку, т.к. SyncProducer - это обёртка над AsyncProducer-ом) ?
func (p *Producer) produce(
	ctx context.Context,
	topic string,
	key []byte,
	headers map[string][]byte,
	event encoding.BinaryMarshaler,
) (partition int32, offset int64, e error) {
	e = tracing.SpanWrap(ctx, "kafka.produce", func(ctx context.Context) error {
		tracing.AddTagsToSpan(ctx, map[string]interface{}{"event.topic": topic})
		metrics.HandleKafkaMessage(false, topic)

		eventData, err := event.MarshalBinary()
		if err != nil {
			return errors.Wrap(err, "simple event serialize")
		}

		msg := &sarama.ProducerMessage{Topic: topic, Value: sarama.ByteEncoder(eventData)}

		if key != nil {
			msg.Key = sarama.ByteEncoder(key)
		}

		// TODO: прокинуть теги спана через заголовки
		if ln := len(headers); ln > 0 {
			msg.Headers = make([]sarama.RecordHeader, 0, ln)
			for key, value := range headers {
				msg.Headers = append(msg.Headers, sarama.RecordHeader{Key: []byte(key), Value: value})
			}
		}

		partition, offset, err = p.sp.SendMessage(msg)
		if err != nil {
			return errors.Wrap(err, "send kafka message")
		}

		attrs := map[string]interface{}{
			"partition": partition,
			"offset":    offset,
		}
		tracing.AddEventToSpan(ctx, "message produced", attrs)

		return nil
	}, tracing.WithSpanKind(tracing.SpanKindProducer))

	return
}

func (p *Producer) Close() error {
	return p.sp.Close()
}

type (
	Producer struct {
		sp sarama.SyncProducer
	}
)
