package kafka

import (
	"context"

	"eventslog/src/types"

	"api/generated/grpc/authenticator"
	"tools/errors"
	"tools/infrastructure/kafka"
	"tools/observability/tracing"
	toolsTypes "tools/types"

	"github.com/golang/protobuf/proto"
)

func New(c *NativeConsumer) *Consumer {
	return &Consumer{consumer: c}
}

func (c Consumer) ConsumeEvent(ctx context.Context, handler EventsHandler) error {
	authEventsHandler := func(ctx context.Context, data []byte, _ *kafka.ConsumedMessageInfo) bool {
		var isHandled bool

		err := tracing.SpanWrap(ctx, "consumer.ConsumeEvent.authenticator", func(ctx context.Context) error {
			ev, err := unmarshalAuthDTO(ctx, data)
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

		return isHandled || errors.Is(err, errors.ErrInvalidArgument)
	}

	// TODO addrbook: добавить чтение уведомлений из топика адресной книги
	topicHandlers := map[string]kafka.ConsumerTopicHandlerFunc{
		topicAuthenticatorNotifications: authEventsHandler,
	}

	return c.consumer.Consume(ctx, topicHandlers)
}

func unmarshalAuthDTO(ctx context.Context, data []byte) (*types.EventDTO, error) {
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
	if res.EventId, err = toolsTypes.ParseUUIDBytes(authEvent.EventId); err != nil {
		attrs := map[string]interface{}{"event.id": res.EventId}
		tracing.AddErrorToSpan(ctx, errors.Wrap(err, "authenticator event ID parse"), attrs)
		return nil, errors.Wrap(errors.ErrInvalidArgument, "event ID parse")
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
	topicAuthenticatorNotifications = "authenticator.notifications"
)
