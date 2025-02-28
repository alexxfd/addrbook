package kafka

// TODO addrbook: выпилить
import (
	"encoding/json"
	"fmt"

	"test_service/src/types"

	"testing"

	"github.com/stretchr/testify/require"
)

func TestSimpleEventSerialize(t *testing.T) {
	var (
		testData = []types.SimpleEventDTO{
			{
				NewlyCreated: false,

				SimpleEntityDTO: types.SimpleEntityDTO{
					ID:      123456,
					Payload: json.RawMessage(`{"pname1": "pvalue1"}`),
				},
			},
			{
				NewlyCreated: true,

				SimpleEntityDTO: types.SimpleEntityDTO{
					ID:      9876543210,
					Payload: json.RawMessage(`[{"pname1": "pvalue1", "pname2": 123}]`),
				},
			},
		}
	)

	t.Run("error", func(t *testing.T) {
		r := require.New(t)

		ev, err := deserializeSimpleEvent([]byte{1, 2, 3})
		r.Error(err)
		r.Nil(ev)
		r.Contains(err.Error(), "length of serialized data must be at least 9 bytes")
	})

	for i, testCase := range testData {
		t.Run(fmt.Sprintf("test case #%d", i+1), func(t *testing.T) {
			r := require.New(t)

			b, err := serializeSimpleEvent(&testCase)
			r.NoError(err)
			r.NotNil(b)

			res, err := deserializeSimpleEvent(b)
			r.NoError(err)
			r.Equal(&testCase, res)
		})
	}
}

func serializeSimpleEvent(dto *types.SimpleEventDTO) ([]byte, error) {
	ev := simpleEvent{dto: dto}
	return ev.MarshalBinary()
}

func deserializeSimpleEvent(b []byte) (*types.SimpleEventDTO, error) {
	var ev simpleEvent
	if err := ev.UnmarshalBinary(b); err != nil {
		return nil, err
	}

	return ev.dto, nil
}
