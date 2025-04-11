//go:build integration
// +build integration

package kafka

import (
	"io"
	"os"
	"time"

	"testing"

	"github.com/stretchr/testify/require"
)

func TestKafka(t *testing.T) {
	host, set := os.LookupEnv(kafkaHostEnvironment)
	if !set {
		t.Skipf("environment variable with kafka host (%s) is not set", kafkaHostEnvironment)
	}

	r := require.New(t)

	closeTest := func(c io.Closer, msg string) {
		r.NoError(c.Close(), msg)
	}

	var opts []Option
	producer, err := NewProducer([]string{host}, opts...)
	r.NoError(err)
	defer closeTest(producer, "producer close")

	consumer, err := NewConsumerGroup([]string{host}, "TEST_CONSUMER_GROUP", opts...)
	r.NoError(err)
	defer closeTest(consumer, "consumer close")

	r.FailNow("TODO addrbook: implement")
}

const (
	kafkaHostEnvironment   = "INT_TEST_KAFKA_HOST"
	retryOnFailureInterval = 100 * time.Millisecond
)

// TODO addrbook: выпилить пример
/*import (
	"context"
	"encoding/json"
	"io"
	"os"
	"sync/atomic"
	"time"

	"test_service/src/types"

	"testing"

	"github.com/stretchr/testify/require"
)

// TODO addrbook: переделать под тесты обобщённого функционала (consumer, producer) и переименовать
func TestSimpleEventQueue(t *testing.T) {
	host, set := os.LookupEnv(kafkaHostEnvironment)
	if !set {
		t.Skipf("environment variable with kafka host (%s) is not set", kafkaHostEnvironment)
	}

	r := require.New(t)

	// --------------------------------------------------------------------------------------------

	producer, err := NewProducer([]string{host})
	r.NoError(err)
	r.NotNil(producer)
	defer func(c io.Closer) { r.NoError(c.Close(), "producer close") }(producer)

	consumer, err := NewConsumer(
		[]string{host},
		simpleEventConsumerGroupID,
		WithConsumerRetryOnFailureInterval(retryOnFailureInterval),
	)
	r.NoError(err)
	r.NotNil(consumer)
	defer func(c io.Closer) { r.NoError(c.Close(), "consumer close") }(consumer)

	// --------------------------------------------------------------------------------------------

	var (
		testEvents = map[uint64]types.SimpleEventDTO{
			123: {
				NewlyCreated: true,

				SimpleEntityDTO: types.SimpleEntityDTO{
					ID:      123,
					Payload: json.RawMessage(`{"pname1": "pvalue1"}`),
				},
			},
			456: {
				NewlyCreated: false,

				SimpleEntityDTO: types.SimpleEntityDTO{
					ID:      456,
					Payload: json.RawMessage(`{"pname2": "pvalue2"}`),
				},
			},
			789: {
				NewlyCreated: false,

				SimpleEntityDTO: types.SimpleEntityDTO{
					ID: 789,
				},
			},
		}
	)

	var counter atomic.Uint64
	consumeCh := make(chan types.SimpleEventDTO, len(testEvents))
	consumerHandler := func(_ context.Context, ev types.SimpleEventDTO) bool {
		curr := counter.Add(1)
		if curr%3 == 0 {
			// Сообщение обработано - надо закоммитить и сдвинуть offset
			consumeCh <- ev
			return true
		}

		// Имитация ошибки - offset коммтить не надо
		return false
	}

	consumedEventsCh := make(chan map[uint64]types.SimpleEventDTO)
	go func() {
		consumedEvents := make(map[uint64]types.SimpleEventDTO, len(testEvents))
		for ev := range consumeCh {
			consumedEvents[ev.ID] = ev
		}
		consumedEventsCh <- consumedEvents
	}()

	ctx, cancel := context.WithCancel(context.Background())
	go func(ctx context.Context) {
		consumer.ConsumeSimpleEvent(ctx, consumerHandler)
		close(consumeCh)
	}(ctx)

	time.Sleep(time.Second)
	for _, ev := range testEvents {
		err := producer.ProduceSimpleEvent(ctx, ev)
		r.NoError(err, ev.ID)
	}

	time.Sleep(3 * retryOnFailureInterval)
	cancel()

	consumedEvents := <-consumedEventsCh

	// --------------------------------------------------------------------------------------------

	r.Equal(testEvents, consumedEvents)
	r.LessOrEqual(uint64(3*len(testEvents)), counter.Load())
}

const (
	kafkaHostEnvironment   = "INT_TEST_KAFKA_HOST"
	retryOnFailureInterval = 100 * time.Millisecond

	simpleEventConsumerGroupID = "INT_TEST_SIMPLE_CG"
)*/
