package kafka

import (
	"context"
	"sync"

	"authenticator/src/types"

	"api/generated/grpc/authenticator"
	"tools/errors"
	"tools/infrastructure/grpc"
	"tools/infrastructure/kafka"
	"tools/observability/tracing"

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

	eventProto := authenticator.Event{
		Number:  ev.Number,
		EventId: ev.Id[:],
		Login:   ev.Login,
		Ts:      timestamppb.New(ev.Ts),
	}

	switch ev.Action {
	case types.UserActionCreated:
		eventProto.Action = authenticator.Event_UserCreated
	case types.UserActionDeleted:
		eventProto.Action = authenticator.Event_UserDeleted
	case types.UserActionLogin:
		eventProto.Action = authenticator.Event_UserLoggedIn
	case types.UserActionLogout:
		eventProto.Action = authenticator.Event_UserLoggedOut
	}

	res, err := grpc.Marshal(&eventProto)
	if err != nil {
		attributes := map[string]interface{}{
			"event.number": ev.Number,
			"event.id":     ev.Id,
			"event.login":  ev.Login,
			"event.action": ev.Action,
			"event.ts":     ev.Ts,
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
