package kafka

import (
	"context"
	"encoding"
	"time"

	"tools/errors"
	"tools/log"
	"tools/observability/metrics"
	"tools/observability/tracing"

	"github.com/IBM/sarama"
)

// TODO addrbook: ? сделать [только] создание из клиента ?
func NewConsumer(hosts []string, groupID string, opts ...ConsumerOption) (*Consumer, error) {
	cfg := consumerConfig{retryOnFailureInterval: defaultRetryInterval}
	for _, opt := range opts {
		opt(&cfg)
	}

	// TODO: проинициализировать sarama.Config и передать вместо nil-а (https://pkg.go.dev/github.com/Shopify/sarama#Config)
	cg, err := sarama.NewConsumerGroup(hosts, groupID, nil)
	if err != nil {
		return nil, err
	}

	return &Consumer{cg: cg, retryOnFailureInterval: cfg.retryOnFailureInterval}, nil
}

func (c *Consumer) Consume(ctx context.Context, topicHandlers map[string]ConsumerTopicHandlerFunc) error {
	topicsNum := len(topicHandlers)
	if topicsNum == 0 {
		return errors.Wrap(errors.ErrInvalidArgument, "no one topic was set")
	}

	topics := make([]string, 0, topicsNum)
	for topicName := range topicHandlers {
		topics = append(topics, topicName)
	}

	handler := &cgHandler{
		topicHandlers: topicHandlers,

		retryOnFailureInterval: c.retryOnFailureInterval,
	}

	for ctx.Err() == nil {
		// `Consume` should be called inside an infinite loop, when a
		// server-side rebalance happens, the Consumer session will need to be
		// recreated to get the new claims
		if err := c.cg.Consume(ctx, topics, handler); err != nil {
			switch err {
			case context.Canceled, context.DeadlineExceeded, sarama.ErrClosedConsumerGroup, sarama.ErrClosedClient:
				log.Info("kafka Consumer was stopped")
				return nil
			default:
				log.Errorf("kafka Consumer returns error: %w", err)
			}

			return errors.Wrap(errors.ErrInternalError, err.Error())
		}
	}

	return nil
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
	// TODO addrbook: ? не получится ли слишком длинный спан ? - создавать спан на каждое сообщение
	return tracing.SpanWrap(sess.Context(), "kafka.consume", func(ctx context.Context) error {
		const metadata = ""
		topic := claim.Topic()

		tracing.AddTagsToSpan(ctx, map[string]interface{}{"event.topic": topic})
		metrics.HandleKafkaMessage(true, topic)

		var (
			lastOffset int64
			setOffset  bool
		)

		defer func() {
			if setOffset {
				sess.MarkOffset(topic, claim.Partition(), lastOffset+1, metadata)
			}
		}()

		for msg := range claim.Messages() {
			tracing.AddEventToSpan(
				ctx,
				"event_consumed",
				map[string]interface{}{
					"key":       msg.Key,
					"partition": msg.Partition,
					"offset":    msg.Offset,
				},
			)

			msgHandler, ok := h.topicHandlers[topic]
			if !ok {
				log.Errorf("no handler for topic %s", topic)
				return errors.Wrapf(errors.ErrInternalError, "no handler for topic %s", topic)
			}

			info := ConsumedMessageInfo{
				Key:       msg.Key,
				Partition: msg.Partition,
				Offset:    msg.Offset,
			}
			if ln := len(msg.Headers); ln > 0 {
				info.Headers = make(map[string][]byte, ln)
				for _, h := range msg.Headers {
					if h != nil {
						info.headers[string(h.Key)] = h.Value
					}
				}
			}

			for !msgHandler(ctx, msg.Value, &info) {
				switch err := ctx.Err(); err {
				case nil:
					time.Sleep(h.retryOnFailureInterval)
				default:
					return err
				}
			}

			lastOffset = msg.Offset
			setOffset = true
		}

		return nil
	}, tracing.WithSpanKind(tracing.SpanKindConsumer), tracing.WithNewRoot())
}

func WithConsumerRetryOnFailureInterval(interval time.Duration) ConsumerOption {
	return func(cfg *consumerConfig) {
		cfg.retryOnFailureInterval = interval
	}
}

// TODO addrbook: ? выпилить или причесать и заиспользовать ?
func makeConsumerHandlerFunc[T any](h func(context.Context, *T) bool) ConsumerTopicHandlerFunc {
	return func(ctx context.Context, b []byte, _ *ConsumedMessageInfo) bool {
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

	consumerConfig struct {
		retryOnFailureInterval time.Duration
	}

	ConsumedMessageInfo struct {
		Key       []byte
		Headers   map[string][]byte
		Partition int32
		Offset    int64
	}

	ConsumerTopicHandlerFunc func(ctx context.Context, data []byte, info *ConsumedMessageInfo) (isHandled bool)

	cgHandler struct {
		topicHandlers map[string]ConsumerTopicHandlerFunc

		retryOnFailureInterval time.Duration
	}
)

const (
	defaultRetryInterval = 10 * time.Second
)
