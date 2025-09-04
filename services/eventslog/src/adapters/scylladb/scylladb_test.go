package scylladb

import (
	"context"
	"time"

	"eventslog/src/types"

	"tools/errors"

	"testing"

	"github.com/stretchr/testify/require"
)

func Test_dtoConvert(t *testing.T) {
	var (
		tsNow = time.Now().UTC().Round(time.Second)

		uuids = [][16]byte{
			{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15},
			{0, 15, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14},
			{10, 11, 12, 13, 14, 15, 1, 2, 3, 4, 5, 6, 7, 8, 9, 0},
			{15, 1, 2, 10, 11, 12, 13, 14, 3, 4, 5, 6, 7, 8, 9, 0},
			{15, 1, 2, 7, 8, 9, 4, 5, 6, 1, 10, 11, 12, 13, 14, 3},
			{15, 1, 2, 10, 11, 12, 13, 14, 3, 7, 8, 9, 4, 5, 6, 1},
			{15, 1, 2, 10, 11, 12, 4, 5, 6, 1, 13, 14, 3, 7, 8, 9},
			{15, 10, 11, 12, 13, 14, 3, 7, 8, 9, 4, 1, 2, 5, 6, 1},
			{15, 12, 13, 14, 3, 7, 8, 9, 4, 1, 2, 10, 11, 5, 6, 1},
			{15, 3, 7, 8, 9, 4, 1, 2, 5, 10, 11, 12, 13, 14, 6, 1},
		}

		eventsDTO = []types.EventDTO{
			{
				UserLogin: "some_user1",
				Ts:        tsNow.Add(-10 * time.Second),
				EventID:   uuids[0],
				Action:    types.ActionUserCreated,
			},
			{
				UserLogin: "some_user2",
				Ts:        tsNow.Add(-8 * time.Second),
				EventID:   uuids[1],
				Action:    types.ActionUserLogin,
			},
			{
				UserLogin: "some_user3",
				Ts:        tsNow.Add(-7 * time.Second),
				EventID:   uuids[2],
				ContactID: uuids[3],
				Action:    types.ActionContactCreated,
			},
			{
				UserLogin: "some_user4",
				Ts:        tsNow.Add(-5 * time.Second),
				EventID:   uuids[4],
				ContactID: uuids[5],
				Action:    types.ActionContactUpdated,
			},
			{
				UserLogin: "some_user5",
				Ts:        tsNow.Add(-4 * time.Second),
				EventID:   uuids[6],
				ContactID: uuids[7],
				Action:    types.ActionContactDeleted,
			},
			{
				UserLogin: "some_user6",
				Ts:        tsNow.Add(-3 * time.Second),
				EventID:   uuids[8],
				Action:    types.ActionUserLogout,
			},
			{
				UserLogin: "some_user7",
				Ts:        tsNow.Add(time.Second),
				EventID:   uuids[9],
				Action:    types.ActionUserDeleted,
			},
		}

		eventsDB = []dbEvent{
			{
				Login:   "some_user1",
				Ts:      tsNow.Add(-10 * time.Second),
				EventID: uuids[0],
				Action:  1,
			},
			{
				Login:   "some_user2",
				Ts:      tsNow.Add(-8 * time.Second),
				EventID: uuids[1],
				Action:  3,
			},
			{
				Login:     "some_user3",
				Ts:        tsNow.Add(-7 * time.Second),
				EventID:   uuids[2],
				ContactID: uuids[3],
				Action:    5,
			},
			{
				Login:     "some_user4",
				Ts:        tsNow.Add(-5 * time.Second),
				EventID:   uuids[4],
				ContactID: uuids[5],
				Action:    7,
			},
			{
				Login:     "some_user5",
				Ts:        tsNow.Add(-4 * time.Second),
				EventID:   uuids[6],
				ContactID: uuids[7],
				Action:    6,
			},
			{
				Login:   "some_user6",
				Ts:      tsNow.Add(-3 * time.Second),
				EventID: uuids[8],
				Action:  4,
			},
			{
				Login:   "some_user7",
				Ts:      tsNow.Add(time.Second),
				EventID: uuids[9],
				Action:  2,
			},
		}
	)

	r := require.New(t)
	r.Nil(dtoToDB(nil))
	for i := range eventsDTO {
		r.Equal(&eventsDB[i], dtoToDB(&eventsDTO[i]), i)
	}

	actualDTO, err := dbToDTO(context.Background(), eventsDB)
	r.NoError(err)
	r.Equal(eventsDTO, actualDTO)

	actualDTO, err = dbToDTO(context.Background(), []dbEvent{{Action: 123}})
	r.ErrorIs(err, errors.ErrInternalError)
}
