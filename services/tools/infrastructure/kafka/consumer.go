package kafka

import (
	"context"
	"encoding"
	"time"

	"test_service/src/log"
	"test_service/src/observability/metrics"
	"test_service/src/observability/tracing"

	"github.com/IBM/sarama"
	"github.com/go-faster/errors"
)

func NewConsumer(hosts []string, groupID string, opts ...ConsumerOption) (*Consumer, error) {
	cfg := consumerConfig{retryOnFailureInterval: defaultRetryInterval}
	for _, opt := range opts {
		opt(&cfg)
	}

	// TODO: ? проинициализировать sarama.Config и передать вместо nil-а (https://pkg.go.dev/github.com/Shopify/sarama#Config) ?
	cg, err := sarama.NewConsumerGroup(hosts, groupID, nil)
	if err != nil {
		return nil, err
	}

	return &Consumer{cg: cg, retryOnFailureInterval: cfg.retryOnFailureInterval}, nil
}

func (c *Consumer) consumeSync(ctx context.Context, topic string, h consumerHandlerFunc) {
	topics := []string{topic}
	handler := &cgHandler{
		topic:      topic,
		msgHandler: h,

		retryOnFailureInterval: c.retryOnFailureInterval,
	}

	for ctx.Err() == nil {
		// `Consume` should be called inside an infinite loop, when a
		// server-side rebalance happens, the Consumer session will need to be
		// recreated to get the new claims
		if err := c.cg.Consume(ctx, topics, handler); err != nil {
			switch err {
			case context.Canceled, context.DeadlineExceeded, sarama.ErrClosedConsumerGroup:
				log.Info("kafka Consumer was stopped")
			default:
				log.Errorf("kafka Consumer returns error: %w", err)
			}

			break
		}
	}
}

func (c *Consumer) Close() error {
	return c.cg.Close()
}

func (cgHandler) Setup(_ sarama.ConsumerGroupSession) error {
	// Начало сессии
	return nil
}

func (cgHandler) Cleanup(_ sarama.ConsumerGroupSession) error {
	// Конец сессии
	return nil
}

func (h cgHandler) ConsumeClaim(
	sess sarama.ConsumerGroupSession,
	claim sarama.ConsumerGroupClaim,
) error {
	return tracing.SpanWrap(sess.Context(), "kafka.consume", func(ctx context.Context) error {
		tracing.AddTagsToSpan(ctx, map[string]interface{}{"event.topic": claim.Topic()})
		metrics.HandleKafkaMessage(true, claim.Topic())

		// TODO: обернуть в span (? выцепить теги из заголовков ?); ? записать в события partition, offset,... ?
		const metadata = ""

		var (
			lastOffset int64
			setOffset  bool
		)

		defer func() {
			if setOffset {
				sess.MarkOffset(claim.Topic(), claim.Partition(), lastOffset+1, metadata)
			}
		}()

		if topic := claim.Topic(); topic != h.topic {
			return errors.Errorf("invalid topic: expected %s, actual %s", topicSimpleEvent, topic)
		}

		for msg := range claim.Messages() {
			tracing.AddEventToSpan(
				ctx,
				"event_consumed",
				map[string]interface{}{
					"key":       msg.Key,
					"partition": msg.Partition,
					"offsrt":    msg.Offset,
				},
			)

			info := consumedMessageInfo{
				key:       msg.Key,
				partition: msg.Partition,
				offset:    msg.Offset,
			}
			if ln := len(msg.Headers); ln > 0 {
				info.headers = make(map[string][]byte, ln)
				for _, h := range msg.Headers {
					if h != nil {
						info.headers[string(h.Key)] = h.Value
					}
				}
			}

			for !h.msgHandler(ctx, msg.Value, &info) {
				if err := ctx.Err(); err != nil {
					return err
				}
				time.Sleep(h.retryOnFailureInterval)
			}

			lastOffset = msg.Offset
			setOffset = true
		}

		return nil
	}, tracing.WithSpanKind(tracing.SpanKindConsumer), tracing.WithSpanRoot())
}

func WithConsumerRetryOnFailureInterval(interval time.Duration) ConsumerOption {
	return func(cfg *consumerConfig) {
		cfg.retryOnFailureInterval = interval
	}
}

func makeConsumerHandlerFunc[T any](h func(context.Context, *T) bool) consumerHandlerFunc {
	return func(ctx context.Context, b []byte, _ *consumedMessageInfo) bool {
		var data T
		var ptr interface{} = &data

		if um, ok := ptr.(encoding.BinaryUnmarshaler); ok {
			if err := um.UnmarshalBinary(b); err != nil {
				log.Errorf("unable to parse kafka message due to: %s", err.Error())
				return true
			}
		} else {
			log.Errorf("internal error: type %T does not support UnmarshalBinary method", data)
			return true
		}

		return h(ctx, &data)
	}
}

type (
	Consumer struct {
		cg sarama.ConsumerGroup

		retryOnFailureInterval time.Duration
	}

	ConsumerOption func(cfg *consumerConfig)

	cgHandler struct {
		topic string

		msgHandler consumerHandlerFunc

		retryOnFailureInterval time.Duration
	}

	consumerConfig struct {
		retryOnFailureInterval time.Duration
	}

	consumedMessageInfo struct {
		key       []byte
		headers   map[string][]byte
		partition int32
		offset    int64
	}

	consumerHandlerFunc func(ctx context.Context, data []byte, info *consumedMessageInfo) (isHandled bool)
)

const (
	defaultRetryInterval = 10 * time.Second
)
