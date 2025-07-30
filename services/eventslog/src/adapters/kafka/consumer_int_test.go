//go:build integration
// +build integration

package kafka

import (
	"context"
	"fmt"
	"io"
	"os"
	"sync/atomic"
	"time"

	"eventslog/src/types"

	"api/generated/grpc/addrbook"
	"api/generated/grpc/authenticator"
	"tools/errors"
	"tools/infrastructure/grpc"
	"tools/infrastructure/kafka"
	toolsTypes "tools/types"

	"golang.org/x/sync/errgroup"
	"google.golang.org/protobuf/types/known/timestamppb"

	"testing"

	"github.com/stretchr/testify/require"
)

func TestConsumeEvent(t *testing.T) {
	var (
		ts = time.Now().UTC()

		uuids = []toolsTypes.UUID{
			toolsTypes.NewUUID(),
			toolsTypes.NewUUID(),
			toolsTypes.NewUUID(),
			toolsTypes.NewUUID(),
			toolsTypes.NewUUID(),
			toolsTypes.NewUUID(),
			toolsTypes.NewUUID(),
			toolsTypes.NewUUID(),
			toolsTypes.NewUUID(),
			toolsTypes.NewUUID(),
		}

		testAddressbookEvents = []addrbook.Event{
			addrbook.Event{
				Number:    111,
				EventId:   uuids[0][:],
				ContactId: uuids[3][:],
				Login:     "user1",
				Action:    addrbook.Event_ContactCreated,
				Ts:        timestamppb.New(ts.Add(-10 * time.Second)),
			},
			addrbook.Event{
				Number:    222,
				EventId:   uuids[1][:],
				ContactId: uuids[4][:],
				Login:     "user2",
				Action:    addrbook.Event_ContactDeleted,
				Ts:        timestamppb.New(ts.Add(10 * time.Second)),
			},
			addrbook.Event{
				Number:    333,
				EventId:   uuids[2][:],
				ContactId: uuids[5][:],
				Login:     "user3",
				Action:    addrbook.Event_ContactUpdated,
				Ts:        timestamppb.New(ts),
			},
		}

		testAuthenticatorEvents = []authenticator.Event{
			authenticator.Event{
				Number:  123,
				EventId: uuids[6][:],
				Login:   "user1",
				Action:  authenticator.Event_UserCreated,
				Ts:      timestamppb.New(ts.Add(-10 * time.Second)),
			},
			authenticator.Event{
				Number:  456,
				EventId: uuids[7][:],
				Login:   "user2",
				Action:  authenticator.Event_UserDeleted,
				Ts:      timestamppb.New(ts.Add(-10 * time.Second)),
			},
			authenticator.Event{
				Number:  789,
				EventId: uuids[8][:],
				Login:   "user3",
				Action:  authenticator.Event_UserLoggedIn,
				Ts:      timestamppb.New(ts.Add(-10 * time.Second)),
			},
			authenticator.Event{
				Number:  1000,
				EventId: uuids[9][:],
				Login:   "user4",
				Action:  authenticator.Event_UserLoggedOut,
				Ts:      timestamppb.New(ts.Add(-10 * time.Second)),
			},
		}

		expectDTO = map[toolsTypes.UUID]*types.EventDTO{
			uuids[0]: &types.EventDTO{
				Number:    111,
				EventID:   uuids[0],
				ContactID: uuids[3],
				UserLogin: "user1",
				Action:    types.ActionContactCreated,
				Ts:        ts.Add(-10 * time.Second),
			},
			uuids[1]: &types.EventDTO{
				Number:    222,
				EventID:   uuids[1],
				ContactID: uuids[4],
				UserLogin: "user2",
				Action:    types.ActionContactDeleted,
				Ts:        ts.Add(10 * time.Second),
			},
			uuids[2]: &types.EventDTO{
				Number:    333,
				EventID:   uuids[2],
				ContactID: uuids[5],
				UserLogin: "user3",
				Action:    types.ActionContactUpdated,
				Ts:        ts,
			},
			uuids[6]: &types.EventDTO{
				Number:    123,
				EventID:   uuids[6],
				UserLogin: "user1",
				Action:    types.ActionUserCreated,
				Ts:        ts.Add(-10 * time.Second),
			},
			uuids[7]: &types.EventDTO{
				Number:    456,
				EventID:   uuids[7],
				UserLogin: "user2",
				Action:    types.ActionUserDeleted,
				Ts:        ts.Add(-10 * time.Second),
			},
			uuids[8]: &types.EventDTO{
				Number:    789,
				EventID:   uuids[8],
				UserLogin: "user3",
				Action:    types.ActionUserLogin,
				Ts:        ts.Add(-10 * time.Second),
			},
			uuids[9]: &types.EventDTO{
				Number:    1000,
				EventID:   uuids[9],
				UserLogin: "user4",
				Action:    types.ActionUserLogout,
				Ts:        ts.Add(-10 * time.Second),
			},
		}
	)

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	errgrp, ctx := errgroup.WithContext(ctx)
	defer errgrp.Wait()

	producer, consumer := connect(t)

	r := require.New(t)
	defer func(pCloser, cCloser io.Closer) {
		r.NoError(pCloser.Close(), "producer close")
		r.NoError(cCloser.Close(), "consumer close")
	}(producer, consumer)

	eventsConsumer := New(consumer)

	// --------------------------------------------------------------------------------------------

	dtoCh := make(chan *types.EventDTO, 10)
	eventsHandler := makeConsumerHandler(
		func(_ context.Context, ev *types.EventDTO) error {
			dtoCh <- ev
			return nil
		},
	)

	var finishedProduceCounter atomic.Uint32
	ctxConsumer, consumeCancel := context.WithCancel(ctx)
	errgrp.Go(func() error {
		err := eventsConsumer.ConsumeEvent(ctxConsumer, eventsHandler)
		close(dtoCh)
		return err
	})

	time.Sleep(5 * time.Second)

	errgrp.Go(
		func() error {
			defer func() {
				if finishedProduceCounter.Add(1) == 2 {
					time.Sleep(30 * time.Second)
					consumeCancel()
				}
			}()

			for _, ev := range testAddressbookEvents {
				data, err := grpc.Marshal(&ev)
				if err != nil {
					return errors.Wrap(err, "addressbook event marshal")
				}

				_, _, err = producer.Produce(ctx, topicAddressbookNotifications, nil, nil, data)
				if err != nil {
					return errors.Wrap(err, "addressbook event produce")
				}

				time.Sleep(10 * time.Millisecond)
			}

			return nil
		},
	)

	errgrp.Go(
		func() error {
			defer func() {
				if finishedProduceCounter.Add(1) == 2 {
					time.Sleep(30 * time.Second)
					consumeCancel()
				}
			}()

			for _, ev := range testAuthenticatorEvents {
				data, err := grpc.Marshal(&ev)
				if err != nil {
					return errors.Wrap(err, "authenticator event marshal")
				}

				_, _, err = producer.Produce(ctx, topicAuthenticatorNotifications, nil, nil, data)
				if err != nil {
					return errors.Wrap(err, "authenticator event produce")
				}

				time.Sleep(10 * time.Millisecond)
			}

			return nil
		},
	)

	// --------------------------------------------------------------------------------------------

	actualDTO := make(map[toolsTypes.UUID]*types.EventDTO, len(expectDTO))
	for ev := range dtoCh {
		actualDTO[ev.EventID] = ev
	}
	r.NoError(errgrp.Wait())
	r.Equal(expectDTO, actualDTO)
}

func connect(t *testing.T) (*kafka.Producer, *NativeConsumer) {
	const (
		intTestEnabled  = "INT_TEST_EVENTSLOG_KAFKA_ENABLED"
		hostEnvironment = "INT_TEST_EVENTSLOG_KAFKA_HOST"
	)

	if _, set := os.LookupEnv(intTestEnabled); !set {
		t.Skip("eventslog kafka integration tests are disabled")
	}

	r := require.New(t)
	host, set := os.LookupEnv(hostEnvironment)
	r.True(set, fmt.Sprintf("variable %s must be set", hostEnvironment))

	producer, err := kafka.NewProducer([]string{host})
	r.NoError(err)

	var success bool
	defer func(c io.Closer) {
		if !success {
			c.Close()
		}
	}(producer)

	consumerGroup, err := kafka.NewConsumerGroup([]string{host}, consumerGroupName)
	r.NoError(err)

	success = true
	return producer, consumerGroup
}

func makeConsumerHandler(h func(context.Context, *types.EventDTO) error) eventsHandlerImpl {
	return eventsHandlerImpl(h)
}

func (impl eventsHandlerImpl) StoreEvent(ctx context.Context, ev *types.EventDTO) error {
	return impl(ctx, ev)
}

type (
	eventsHandlerImpl func(context.Context, *types.EventDTO) error
)

const (
	consumerGroupName = "eventslog_consumer_group_test"
)
