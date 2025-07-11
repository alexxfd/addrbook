//go:build integration
// +build integration

package kafka

import (
	"context"

	"eventslog/src/types"

	"tools/infrastructure/kafka"

	"testing"

	"github.com/stretchr/testify/require"
)

func TestConsumeEvent(t *testing.T) {
	t.Fatal("TODO addrbook: implement")

	producer, consumer := connect(t)
}

func connect(t *testing.T) (*kafka.Producer, *NativeConsumer) {}

func makeConsumerHandler(h func(context.Context, *types.EventDTO) error) eventsHandlerImpl {
	return eventsHandlerImpl(h)
}

func (impl eventsHandlerImpl) StoreEvent(ctx context.Context, ev *types.EventDTO) error {
	return impl(ctx, ev)
}

type (
	eventsHandlerImpl func(context.Context, *types.EventDTO) error
)

const ()
