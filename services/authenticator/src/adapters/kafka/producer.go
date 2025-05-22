package kafka

import (
	"context"
	"sync"

	"authenticator/src/types"

	"api/generated/grpc/authenticator"
	"tools/errors"
	"tools/infrastructure/kafka"
	"tools/observability/tracing"

	"github.com/golang/protobuf/proto"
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

// TODO addrbook: выпилить или заиспользовать+протестировать
func (p *Producer) AsyncProduceEvents(
	ctx context.Context,
	out chan<- types.EventDTOWithError,
	stopper chan<- struct{},
	events ...*types.EventDTO,
) {
	var wg sync.WaitGroup
	defer func() {
		wg.Wait()
		if stopper != nil {
			close(stopper)
		}
	}()

	makeCallback := func(ev *types.EventDTO) kafka.MessageProduceHandler {
		return func(_ *kafka.ProducerMessage, errProduce error) {
			defer wg.Done()
			if out != nil {
				out <- types.EventDTOWithError{Event: ev, Error: errProduce}
			}
		}
	}

	tracing.SpanWrap(ctx, "kafka.AsyncProduceEvents", func(ctx context.Context) (errProduce error) {
		for _, ev := range events {
			key, headers, callback := []byte(ev.Login), map[string][]byte{}, makeCallback(ev)
			data, err := marshalDto(ctx, ev)
			if err != nil {
				out <- types.EventDTOWithError{Event: ev, Error: err}
				if errProduce != nil {
					errProduce = err
				}
				continue
			}

			wg.Add(1)
			if err := p.producer.ProduceAsync(ctx, topicNotifications, key, headers, data, callback); err != nil {
				callback(nil, err)
				if errProduce == nil {
					errProduce = errors.Wrap(err, "async produce message")
				}
			}
		}

		return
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
	const nanosecInSecond = 1000000000

	if ev == nil {
		return nil, nil
	}

	nanosec := ev.Ts.UTC().Nanosecond()
	eventProto := authenticator.Event{
		Number:  ev.Number,
		EventId: ev.Id[:],
		Login:   ev.Login,
		Ts: &timestamppb.Timestamp{
			Seconds: int64(nanosec / nanosecInSecond),
			Nanos:   int32(nanosec % nanosecInSecond),
		},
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

	res, err := proto.Marshal(&eventProto)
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
