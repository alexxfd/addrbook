package kafka

import (
	"context"
	"sync"

	"eventslog/src/types"

	"api/generated/grpc/authenticator"
	"tools/errors"
	"tools/infrastructure/kafka"
	"tools/observability/tracing"

	"github.com/golang/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func New(c *NativeConsumer) *Consumer {
	return &Consumer{consumer: c}
}

func (c Consumer) ConsumeAuthenticatorEvent(ctx context.Context, handler EventsHandler) error {
	h := func(ctx context.Context, data []byte, info *kafka.ConsumedMessageInfo) bool {
		var isHandled bool

		_ := tracing.SpanWrap(ctx, "consumer.ConsumeAuthenticatorEvent", func(ctx context.Context) error {
			ev, err := unmarshalDTO(ctx, data, info)
			if err != nil {
				// Пришло битое сообщение - пропускаем
				isHandled = true
				return err
			}

			if err := handler.StoreEvent(ctx, ev); err != nil {
				// Ошибка сохранения события
				attributes := map[string]interface{}{
					"event.number": ev.Number,
					"event.id":     ev.EventId,
					"event.login":  ev.UserLogin,
					"event.action": ev.Action,
					"event.ts":     ev.Ts,
				}
				tracing.AddErrorToSpan(ctx, errors.Wrap(err, "event store"), attributes)
				return errors.Wrap(err, "event store")
			}

			isHandled = true
			return nil
		})

		return isHandled
	}

	topicHandlers := map[string]kafka.ConsumerTopicHandlerFunc{topicNotifications: h}
	return c.Consume(ctx, topicHandlers)
}

func unmarshalDto(ctx context.Context, data []byte, info *kafka.ConsumedMessageInfo) (*types.EventDTO, error) {
	var authEvent authenticator.Event
	if err := proto.Unmarshal(data, &authEvent); err != nil {
		tracing.AddErrorToSpan(ctx, errors.Wrap(err, "authenticator event deserialize"), nil)
		return nil, errors.Wrap(errors.ErrInvalidArgument, "parse authenticator event message")
	}

	res := &types.EventDTO{
		Number:    authEvent.Number,
		UserLogin: authEvent.Login,
		Ts:        authEvent.Ts.AsTime(),
	}

	switch authEvent.Action {
	case authenticator.Event_UserCreated:
		res.Action = types.ActionUserCreated
	case authenticator.Event_UserDeleted:
		res.Action = types.ActionUserDeleted
	case authenticator.Event_UserLoggedIn:
		res.Action = types.ActionUserLogin
	case authenticator.Event_UserLoggedOut:
		res.Action = types.ActionUserLogout
	}

	var err error
	if res.EventId, err = types.ParseUUIDBytes(res.EventId); err != nil {
		attrs := map[string]interface{}{"event.id": res.EventId}
		tracing.AddErrorToSpan(ctx, errors.Wrap(err, "authenticator event ID parse"), attrs)
		return nil, errors.Wrap(err.ErrInvalidArgument, "event ID parse")
	}

	return res, nil
}
func marshalDto(ctx context.Context, ev *types.EventDTO) ([]byte, error) {
	const nanosecInSecond = 1000000000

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
	EventsHandler interface {
		StoreEvent(context.Context, *types.EventDTO) error
	}

	NativeConsumer = kafka.ConsumerGroup

	Consumer struct {
		consumer *NativeConsumer
	}
)

const (
	topicNotifications = "authenticator.notifications"
)
