//go:build integration
// +build integration

package kafka

import (
	"context"
	"fmt"
	"math/rand"
	"os"
	"sync/atomic"
	"time"

	"testing"

	"github.com/stretchr/testify/require"
)

func TestKafka(t *testing.T) {
	const (
		topicPrefix = "int_test"

		retryOnFailureInterval = 1 * time.Second
	)

	topic := fmt.Sprintf("%s_%d", topicPrefix, rand.Uint64())

	var (
		testCase = []event{
			{
				key: "123",
				headers: map[string]string{
					"param1_name": "param1_value",
					"param2_name": "param2_value",
					"param3_name": "param3_value",
					"param4_name": "param4_value",
				},
				data: "message1",
			},
			{
				key:     "456",
				headers: map[string]string{},
				data:    "message2",
			},
			{
				key: "789",
				headers: map[string]string{
					"param1_name": "param1_value",
					"param3_name": "param3_value",
				},
				data: "message3",
			},
		}
	)

	host, set := os.LookupEnv(kafkaHostEnvironment)
	if !set {
		t.Skipf("environment variable with kafka host (%s) is not set", kafkaHostEnvironment)
	}

	var (
		counter  atomic.Uint64
		consumed atomic.Uint64
	)

	r := require.New(t)

	var opts []Option
	producer, err := NewProducer([]string{host}, opts...)
	r.NoError(err)

	consumer, err := NewConsumerGroup([]string{host}, "TEST_CONSUMER_GROUP", opts...)
	r.NoError(err)
	consumer.retryOnFailureInterval = retryOnFailureInterval

	timeout := 3*retryOnFailureInterval*time.Duration(len(testCase)) + 3*time.Second
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	// --------------------------------------------------------------------------------------------

	consumedEvents := make(chan *event, len(testCase))
	go func(ctx context.Context, in chan<- *event) {
		handler := func(ctx context.Context, data []byte, info *ConsumedMessageInfo) bool {
			r.LessOrEqual(int(consumed.Load()), len(testCase))
			curr := counter.Add(1)
			if curr%3 != 0 {
				// Имитация ошибки - offset коммитить не надо
				return false
			}

			ev := &event{key: string(info.Key), data: string(data)}
			ev.headers = make(map[string]string, len(info.Headers))
			for key, value := range info.Headers {
				ev.headers[key] = string(value)
			}

			// Сообщение обработано - надо закоммитить и сдвинуть offset
			in <- ev
			if consumed.Add(1) == uint64(len(testCase)) {
				close(in)
			}

			return true
		}

		if err := consumer.Consume(ctx, map[string]ConsumerTopicHandlerFunc{topic: handler}); err != nil {
			t.Error(err.Error())
			cancel()
		}
	}(ctx, consumedEvents)

	// Т.к. consumer после запуска пропустит ранее записанные сообщения
	time.Sleep(time.Second)
	expected := make(map[string]*event, len(testCase))
	for i := range testCase {
		tCase := &testCase[i]
		expected[tCase.key] = tCase

		headers := make(map[string][]byte, len(tCase.headers))
		for key, value := range tCase.headers {
			headers[key] = []byte(value)
		}

		_, _, err := producer.Produce(ctx, topic, []byte(tCase.key), headers, []byte(tCase.data))
		r.NoError(err, i)
	}

	r.NoError(producer.Close())

	actual := make(map[string]*event, len(testCase))

	for run := true; run; {
		select {
		case ev, ok := <-consumedEvents:
			run = ok
			if ev != nil {
				actual[ev.key] = ev
			}
		case <-ctx.Done():
			run = false
		}
	}

	r.NoError(consumer.Close())

	// --------------------------------------------------------------------------------------------

	r.Equal(expected, actual)
	r.Equal(len(testCase), int(consumed.Load()))
	r.LessOrEqual(uint64(3*len(actual)), counter.Load())
}

type (
	event struct {
		key     string
		headers map[string]string
		data    string
	}
)

const (
	kafkaHostEnvironment   = "INT_TEST_KAFKA_HOST"
	retryOnFailureInterval = 100 * time.Millisecond
)
