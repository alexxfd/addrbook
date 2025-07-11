package kafka

import (
	"context"
	"fmt"
	"time"

	"eventslog/src/types"

	"api/generated/grpc/addrbook"
	"api/generated/grpc/authenticator"
	"tools/errors"
	"tools/infrastructure/grpc"
	// "tools/infrastructure/kafka"

	"google.golang.org/protobuf/types/known/timestamppb"
	toolsTypes "tools/types"

	"testing"

	"github.com/stretchr/testify/require"
)

func Test_unmarshalAuthDTO(t *testing.T) {
	var (
		ctx = context.Background()

		ts = time.Now().UTC()

		uuids = []toolsTypes.UUID{
			toolsTypes.NewUUID(),
			toolsTypes.NewUUID(),
			toolsTypes.NewUUID(),
			toolsTypes.NewUUID(),
		}

		testCases = []struct {
			event  authenticator.Event
			expDTO *types.EventDTO
			errMsg string
			hasErr bool
		}{
			{
				event: authenticator.Event{
					Number:  123456,
					EventId: uuids[0][:],
					Login:   "user1",
					Action:  authenticator.Event_UserCreated,
					Ts:      timestamppb.New(ts.Add(-10 * time.Second)),
				},
				expDTO: &types.EventDTO{
					Number:    123456,
					EventID:   uuids[0],
					UserLogin: "user1",
					Action:    types.ActionUserCreated,
					Ts:        ts.Add(-10 * time.Second),
				},
			},
			{
				event: authenticator.Event{
					Number:  111111,
					EventId: uuids[1][:],
					Login:   "user2",
					Action:  authenticator.Event_UserDeleted,
					Ts:      timestamppb.New(ts.Add(-10 * time.Second)),
				},
				expDTO: &types.EventDTO{
					Number:    111111,
					EventID:   uuids[1],
					UserLogin: "user2",
					Action:    types.ActionUserDeleted,
					Ts:        ts.Add(-10 * time.Second),
				},
			},
			{
				event: authenticator.Event{
					Number:  9876543,
					EventId: uuids[2][:],
					Login:   "user3",
					Action:  authenticator.Event_UserLoggedIn,
					Ts:      timestamppb.New(ts.Add(-10 * time.Second)),
				},
				expDTO: &types.EventDTO{
					Number:    9876543,
					EventID:   uuids[2],
					UserLogin: "user3",
					Action:    types.ActionUserLogin,
					Ts:        ts.Add(-10 * time.Second),
				},
			},
			{
				event: authenticator.Event{
					Number:  13579,
					EventId: uuids[3][:],
					Login:   "user4",
					Action:  authenticator.Event_UserLoggedOut,
					Ts:      timestamppb.New(ts.Add(-10 * time.Second)),
				},
				expDTO: &types.EventDTO{
					Number:    13579,
					EventID:   uuids[3],
					UserLogin: "user4",
					Action:    types.ActionUserLogout,
					Ts:        ts.Add(-10 * time.Second),
				},
			},
			{
				event: authenticator.Event{
					EventId: []byte{0, 1, 2, 3},
				},
				hasErr: true,
				errMsg: "event ID parse",
			},
		}
	)

	for i, tCase := range testCases {
		t.Run(fmt.Sprintf("test case #%d", i+1), func(t *testing.T) {
			r := require.New(t)

			data, err := grpc.Marshal(&tCase.event)
			r.NoError(err)

			dto, err := unmarshalAuthDTO(ctx, data)
			if !tCase.hasErr {
				r.NoError(err)
			} else {
				r.ErrorIs(err, errors.ErrInvalidArgument)
				r.Contains(err.Error(), tCase.errMsg)
			}

			if dto != nil {
				dto.Ts = timestamppb.New(dto.Ts).AsTime()
			}
			r.Equal(tCase.expDTO, dto)
		})
	}
}

func Test_unmarshalAbDTO(t *testing.T) {
	var (
		ctx = context.Background()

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
		}

		testCases = []struct {
			event  addrbook.Event
			expDTO *types.EventDTO
			errMsg string
			hasErr bool
		}{
			{
				event: addrbook.Event{
					Number:    123456,
					EventId:   uuids[0][:],
					ContactId: uuids[3][:],
					Login:     "user1",
					Action:    addrbook.Event_ContactCreated,
					Ts:        timestamppb.New(ts.Add(-10 * time.Second)),
				},
				expDTO: &types.EventDTO{
					Number:    123456,
					EventID:   uuids[0],
					ContactID: uuids[3],
					UserLogin: "user1",
					Action:    types.ActionContactCreated,
					Ts:        ts.Add(-10 * time.Second),
				},
			},
			{
				event: addrbook.Event{
					Number:    111111,
					EventId:   uuids[1][:],
					ContactId: uuids[4][:],
					Login:     "user2",
					Action:    addrbook.Event_ContactDeleted,
					Ts:        timestamppb.New(ts.Add(-10 * time.Second)),
				},
				expDTO: &types.EventDTO{
					Number:    111111,
					EventID:   uuids[1],
					ContactID: uuids[4],
					UserLogin: "user2",
					Action:    types.ActionContactDeleted,
					Ts:        ts.Add(-10 * time.Second),
				},
			},
			{
				event: addrbook.Event{
					Number:    9876543,
					EventId:   uuids[2][:],
					ContactId: uuids[5][:],
					Login:     "user3",
					Action:    addrbook.Event_ContactUpdated,
					Ts:        timestamppb.New(ts.Add(-10 * time.Second)),
				},
				expDTO: &types.EventDTO{
					Number:    9876543,
					EventID:   uuids[2],
					ContactID: uuids[5],
					UserLogin: "user3",
					Action:    types.ActionContactUpdated,
					Ts:        ts.Add(-10 * time.Second),
				},
			},
			{
				event: addrbook.Event{
					EventId: []byte{0, 1, 2, 3},
				},
				hasErr: true,
				errMsg: "event ID parse",
			},
			{
				event: addrbook.Event{
					EventId:   uuids[0][:],
					ContactId: []byte{9, 8, 7, 6, 5, 4, 3, 2, 1, 0},
				},
				hasErr: true,
				errMsg: "contact ID parse",
			},
		}
	)

	for i, tCase := range testCases {
		t.Run(fmt.Sprintf("test case #%d", i+1), func(t *testing.T) {
			r := require.New(t)

			data, err := grpc.Marshal(&tCase.event)
			r.NoError(err)

			dto, err := unmarshalAbDTO(ctx, data)
			if !tCase.hasErr {
				r.NoError(err)
			} else {
				r.ErrorIs(err, errors.ErrInvalidArgument)
				r.Contains(err.Error(), tCase.errMsg)
			}

			if dto != nil {
				dto.Ts = timestamppb.New(dto.Ts).AsTime()
			}
			r.Equal(tCase.expDTO, dto)
		})
	}
}
