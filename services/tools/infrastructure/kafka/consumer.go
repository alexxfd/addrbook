package kafka

import (
	"context"
	"time"

	"tools/errors"
	"tools/log"
	"tools/observability/metrics"
	"tools/observability/tracing"

	"github.com/IBM/sarama"
)

func NewConsumerGroup(hosts []string, groupID string, opts ...Option) (*ConsumerGroup, error) {
	cfg := sarama.NewConfig()
	for _, opt := range opts {
		opt(cfg)
	}

	cg, err := sarama.NewConsumerGroup(hosts, groupID, cfg)
	if err != nil {
		return nil, err
	}

	return &ConsumerGroup{cg: cg, retryOnFailureInterval: defaultRetryInterval}, nil
}

func (c *ConsumerGroup) Consume(ctx context.Context, topicHandlers map[string]ConsumerTopicHandlerFunc) error {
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
				log.Info("kafka Consume was stopped")
				return nil
			default:
				log.Errorf("kafka Consume returns error: %w", err)
			}

			return errors.Wrap(errors.ErrInternalError, err.Error())
		}
	}

	return nil
}

func (c *ConsumerGroup) Close() error {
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
	const metadata = ""

	topic := claim.Topic()

	msgHandler, ok := h.topicHandlers[topic]
	if !ok {
		log.Errorf("unexpected topic %s", topic)
		return errors.Wrapf(errors.ErrInternalError, "unexpected topic %s", topic)
	}

	var lastOffset int64 = -1

	for {
		var (
			msg *sarama.ConsumerMessage
			ok  bool
		)

		// Если в claim-е есть сообщение - обрабатываем
		// Если нет - сдвигаем offset (если нужно) и ждём, когда появится сообщение
		select {
		case msg, ok = <-claim.Messages():
		default:
			if lastOffset > 0 {
				sess.MarkOffset(topic, claim.Partition(), lastOffset+1, metadata)
				lastOffset = -1
			}

			msg, ok = <-claim.Messages()
		}

		if !ok {
			// Канал с сообщениями закрыт
			if lastOffset > 0 {
				sess.MarkOffset(topic, claim.Partition(), lastOffset+1, metadata)
				lastOffset = -1
			}
			break
		}

		err := tracing.SpanWrap(
			sess.Context(),
			"kafka.consume",
			func(ctx context.Context) (err error) {
				lastOffset, err = h.handleMessage(ctx, msg, msgHandler)
				return
			},
			tracing.WithSpanKind(tracing.SpanKindConsumer),
			tracing.WithNewRoot(),
		)
		if err != nil {
			return err
		}
	}

	return nil
}

func (h cgHandler) handleMessage(
	ctx context.Context,
	msg *sarama.ConsumerMessage,
	msgHandler ConsumerTopicHandlerFunc,
) (int64, error) {
	tracing.AddTagsToSpan(ctx, map[string]interface{}{"event.topic": msg.Topic})
	tracing.AddEventToSpan(
		ctx,
		"event_consumed",
		map[string]interface{}{
			"key":       msg.Key,
			"partition": msg.Partition,
			"offset":    msg.Offset,
		},
	)

	for !msgHandler(ctx, msg.Value, infoFromMessage(msg)) {
		switch err := ctx.Err(); err {
		case nil:
			metrics.HandleKafkaMessage(true, msg.Topic, errNotHandled)
			time.Sleep(h.retryOnFailureInterval)
		default:
			metrics.HandleKafkaMessage(true, msg.Topic, err)
			return -1, err
		}
	}

	metrics.HandleKafkaMessage(true, msg.Topic, nil)
	return msg.Offset, nil
}

func infoFromMessage(msg *sarama.ConsumerMessage) *ConsumedMessageInfo {
	if msg == nil {
		return nil
	}

	info := &ConsumedMessageInfo{
		Key:       msg.Key,
		Partition: msg.Partition,
		Offset:    msg.Offset,
	}

	if ln := len(msg.Headers); ln > 0 {
		info.Headers = make(map[string][]byte, ln)
		for _, h := range msg.Headers {
			if h != nil {
				info.Headers[string(h.Key)] = h.Value
			}
		}
	}

	return info
}

type (
	ConsumerGroup struct {
		cg sarama.ConsumerGroup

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

var (
	errNotHandled = errors.New("message was not handled")
)

const (
	defaultRetryInterval = 10 * time.Second
)
