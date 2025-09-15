package kafka

import (
	"context"

	"addrbook/src/types"

	"tools/errors"
	"tools/infrastructure/grpc"
	"tools/infrastructure/kafka"
	"tools/observability/tracing"

	"api/generated/grpc/addrbook"

	"google.golang.org/protobuf/types/known/timestamppb"
)

func New(p *NativeProducer) *Producer {
	return &Producer{producer: p}
}

func (p *Producer) ProduceEvent(ctx context.Context, ev *types.EventDTO) error {
	return tracing.SpanWrap(ctx, "kafka.ProduceEvent", func(ctx context.Context) error {
		if ev == nil {
			return errors.Wrap(errors.ErrInvalidArgument, "nil event")
		}

		key, headers := []byte(ev.Login), map[string][]byte{}
		data, err := marshalDto(ctx, ev)
		if err != nil {
			return err
		}
		_, _, err = p.producer.Produce(ctx, topicNotifications, key, headers, data)
		return errors.Wrap(err, "event produce")
	})
}

func intToBytes(val int) []byte {
	res := make([]byte, 8)

	for i := range res {
		res[i] = byte(0xFF & (val >> 8 * i))
	}

	return res
}

func bytesToInt(b []byte) int {
	var res int

	if len(b) > 8 {
		b = b[0:8]
	}

	for i := range b {
		res |= int(b[i]) << 8 * i
	}

	return res
}

func marshalDto(ctx context.Context, ev *types.EventDTO) ([]byte, error) {
	if ev == nil {
		return nil, nil
	}

	eventProto := addrbook.Event{
		Number:    ev.Number,
		EventId:   ev.EventID[:],
		ContactId: ev.ContactID[:],
		Login:     ev.Login,
		Ts:        timestamppb.New(ev.Ts),
	}

	switch ev.Action {
	case types.ActionContactCreated:
		eventProto.Action = addrbook.Event_ContactCreated
	case types.ActionContactUpdated:
		eventProto.Action = addrbook.Event_ContactUpdated
	case types.ActionContactDeleted:
		eventProto.Action = addrbook.Event_ContactDeleted
	}

	res, err := grpc.Marshal(&eventProto)
	if err != nil {
		attributes := map[string]interface{}{
			"event.number":     ev.Number,
			"event.id":         ev.EventID,
			"event.contact_id": ev.ContactID,
			"event.login":      ev.Login,
			"event.action":     ev.Action,
			"event.ts":         ev.Ts,
		}
		tracing.AddErrorToSpan(ctx, errors.Wrap(err, "event serialize"), attributes)
		return nil, errors.Wrap(errors.ErrInternalError, "event serialize")
	}

	return res, nil
}

type (
	NativeProducer = kafka.Producer

	Producer struct {
		producer *NativeProducer
	}
)

const (
	topicNotifications = "authenticator.notifications"
)
