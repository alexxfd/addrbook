package kafka

// TODO addrbook: выпилить
import (
	"context"
	"encoding/json"

	"test_service/src/observability/tracing"
	"test_service/src/types"

	"github.com/go-faster/errors"
)

func (p *Producer) ProduceSimpleEvent(ctx context.Context, dto types.SimpleEventDTO) error {
	return tracing.SpanWrap(ctx, "kafka.ProduceSimpleEvent", func(ctx context.Context) error {
		_, _, err := p.produce(ctx, topicSimpleEvent, nil, nil, &simpleEvent{dto: &dto})
		return err
	}, tracing.WithSpanKind(tracing.SpanKindProducer))
}

func (c *Consumer) ConsumeSimpleEvent(ctx context.Context, h func(context.Context, types.SimpleEventDTO) bool) {
	handler := func(ctx context.Context, ev *simpleEvent) bool {
		return h(ctx, *ev.dto)
	}
	c.consumeSync(ctx, topicSimpleEvent, makeConsumerHandlerFunc[simpleEvent](handler))
}

func (ev simpleEvent) MarshalBinary() ([]byte, error) {
	if ev.dto == nil {
		return nil, nil
	}

	res := make([]byte, 9, 9+len(ev.dto.Payload))

	if ev.dto.NewlyCreated {
		res[0] = 1
	}

	for i, id := 1, ev.dto.ID; i <= 8; i, id = i+1, id>>8 {
		res[i] = byte(0xFF & id)
	}

	res = append(res, []byte(ev.dto.Payload)...)
	return res, nil
}

func (ev *simpleEvent) UnmarshalBinary(b []byte) error {
	if b == nil {
		ev.dto = nil
		return nil
	}

	if len(b) < 9 {
		return errors.New("length of serialized data must be at least 9 bytes")
	}

	res := new(types.SimpleEventDTO)
	res.NewlyCreated, b = b[0] != 0, b[1:]
	for i, v := range b[0:8] {
		res.ID |= uint64(v) << (8 * i)
	}

	if b = b[8:]; len(b) > 0 {
		res.Payload = json.RawMessage(b)
	}

	ev.dto = res
	return nil
}

type (
	simpleEvent struct {
		dto *types.SimpleEventDTO
	}
)

const (
	topicSimpleEvent = "simple_action_event"
)
