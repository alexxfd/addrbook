//go:build integration
// +build integration

package postgresql

import (
	"testing"
)

func TestAuth(t *testing.T) {
	// TODO addrbook: запилить тесты функционала адаптера (? или лучше отдельно функций ?)
	t.Fatal("TODO addrbook: implement")
}

/*

import (
	"context"
	"encoding/json"
	"time"

	"test_service/src/types"

	"testing"

	"github.com/stretchr/testify/require"
)

func TestSimplePostgres(t *testing.T) {
	const (
		entityID uint64 = 123456
	)

	var (
		testData = types.SimpleEntityDTO{ID: entityID}
	)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	dbConn := connectToDb(ctx, t)

	onAbsence := func(t *testing.T) {
		r := require.New(t)

		dto, err := dbConn.ReadSimpleEvent(ctx, entityID)
		r.Nil(dto)
		r.ErrorIs(err, types.ErrNotFound)

		err = dbConn.UpdateSimpleEvent(ctx, &types.SimpleEntityDTO{ID: entityID})
		r.ErrorIs(err, types.ErrNotFound)

		err = dbConn.DeleteSimpleEvent(ctx, entityID)
		r.ErrorIs(err, types.ErrNotFound)
	}

	t.Run("before creation", onAbsence)

	t.Run("creation and deletion", func(t *testing.T) {
		r := require.New(t)

		testDTO := testData
		err := dbConn.WriteSimpleEvent(ctx, &testDTO)
		r.NoError(err)

		err = dbConn.WriteSimpleEvent(ctx, &testDTO)
		r.ErrorIs(err, types.ErrAlreadyExists)

		dto, err := dbConn.ReadSimpleEvent(ctx, entityID)
		r.NoError(err)
		r.Equal(&testDTO, dto)

		testDTO.Payload = json.RawMessage(`{"pname1": "pvalue1", "pname2": 12345}`)
		err = dbConn.UpdateSimpleEvent(ctx, &testDTO)
		r.NoError(err)

		dto, err = dbConn.ReadSimpleEvent(ctx, entityID)
		r.NoError(err)
		r.Equal(&testDTO, dto)

		err = dbConn.DeleteSimpleEvent(ctx, entityID)
		r.NoError(err)

		err = dbConn.DeleteSimpleEvent(ctx, entityID)
		r.ErrorIs(err, types.ErrNotFound)
	})

	t.Run("after deletion", onAbsence)

	t.Run("db close", func(t *testing.T) {
		require.NoError(t, dbConn.Close(), "postgresql connection close")
	})
}
*/
