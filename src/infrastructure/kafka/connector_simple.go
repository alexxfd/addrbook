package kafka

import (
	"context"
	"encoding/json"
	"time"

	"test_service/src/log"
	"test_service/src/types"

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

func (p *Producer) ProduceSimpleEvent(ctx context.Context, dto types.SimpleEventDTO) error {
	eventData, err := serializeSimpleEvent(&dto)
	if err != nil {
		return errors.Wrap(err, "simple event serialize")
	}

	// TODO: ? запилить остальные поля (https://pkg.go.dev/github.com/Shopify/sarama#ProducerMessage) - как минимум, Key ?
	msg := &sarama.ProducerMessage{
		Topic: topicSimpleEvent,
		// Key:   sarama.StringEncoder(requestID),
		// Headers: []sarama.RecordHeader{{Key: []byte(), Value: []byte()}},
		Value: sarama.ByteEncoder(eventData),
	}

	if _, _, err := p.sp.SendMessage(msg); err != nil {
		return errors.Wrap(err, "send kafka message")
	}

	return nil
}

func (p *Producer) Close() error {
	return p.sp.Close()
}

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

func (c *Consumer) ConsumeSimpleEvent(ctx context.Context, h func(context.Context, types.SimpleEventDTO) bool) {
	topics := []string{topicSimpleEvent}
	handler := &simpleEventConsumerGroupHandler{
		msgHandler:             h,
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
				log.Errorf("kafka Consumer returns error: %v", err)
			}

			break
		}
	}
}

func (c *Consumer) Close() error {
	return c.cg.Close()
}

func (simpleEventConsumerGroupHandler) Setup(_ sarama.ConsumerGroupSession) error {
	// Начало сессии
	return nil
}

func (simpleEventConsumerGroupHandler) Cleanup(_ sarama.ConsumerGroupSession) error {
	// Конец сессии
	return nil
}

func (h simpleEventConsumerGroupHandler) ConsumeClaim(
	sess sarama.ConsumerGroupSession,
	claim sarama.ConsumerGroupClaim,
) error {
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

	if topic := claim.Topic(); topic != topicSimpleEvent {
		return errors.Errorf("invalid topic: expected %s, actual %s", topicSimpleEvent, topic)
	}

	ctx := sess.Context()

	for msg := range claim.Messages() {
		dto, err := deserializeSimpleEvent(msg.Value)
		if err != nil {
			log.Errorf("unable to parse kafka message from topic %s due to: %s", msg.Topic, err.Error())
			sess.MarkMessage(msg, metadata)
			continue
		}

		for !h.msgHandler(ctx, *dto) {
			if err := ctx.Err(); err != nil {
				return err
			}
			time.Sleep(h.retryOnFailureInterval)
		}

		lastOffset = msg.Offset
		setOffset = true
	}

	return nil
}

func serializeSimpleEvent(dto *types.SimpleEventDTO) ([]byte, error) {
	res := make([]byte, 9, 9+len(dto.Payload))

	if dto.NewlyCreated {
		res[0] = 1
	}

	for i, id := 1, dto.ID; i <= 8; i, id = i+1, id>>8 {
		res[i] = byte(0xFF & id)
	}

	res = append(res, []byte(dto.Payload)...)
	return res, nil
}

func deserializeSimpleEvent(b []byte) (*types.SimpleEventDTO, error) {
	if len(b) < 9 {
		return nil, errors.New("length of serialized data must be at least 9 bytes")
	}

	res := new(types.SimpleEventDTO)
	res.NewlyCreated, b = b[0] != 0, b[1:]
	for i, v := range b[0:8] {
		res.ID |= uint64(v) << (8 * i)
	}

	if b = b[8:]; len(b) > 0 {
		res.Payload = json.RawMessage(b)
	}
	return res, nil
}

func WithConsumerRetryOnFailureInterval(interval time.Duration) ConsumerOption {
	return func(cfg *consumerConfig) {
		cfg.retryOnFailureInterval = interval
	}
}

type (
	Producer struct {
		sp sarama.SyncProducer
	}

	Consumer struct {
		cg sarama.ConsumerGroup

		retryOnFailureInterval time.Duration
	}

	ConsumerOption func(cfg *consumerConfig)

	simpleEventConsumerGroupHandler struct {
		msgHandler func(ctx context.Context, dto types.SimpleEventDTO) (isHandled bool)

		retryOnFailureInterval time.Duration
	}

	consumerConfig struct {
		retryOnFailureInterval time.Duration
	}
)

const (
	topicSimpleEvent = "simple_action_event"

	defaultRetryInterval = 10 * time.Second
)
