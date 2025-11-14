package kafka

import (
	"context"
	"sync"

	"addrbook/src/types"

	"tools/errors"
	"tools/infrastructure/grpc"
	"tools/infrastructure/kafka"

	"api/generated/grpc/addrbook"

	"google.golang.org/protobuf/types/known/timestamppb"
)

func New(ctx context.Context, p *NativeProducer) *Producer {
	inputCh := make(chan *types.EventDTO, channelsSize)
	outputCh := make(chan interface {
		Result() (*types.EventDTO, error)
	}, channelsSize)

	res := &Producer{
		ctx:        ctx,
		producer:   p,
		inputChan:  inputCh,
		outputChan: outputCh,
	}

	res.wg.Add(1)
	go func() {
		defer res.wg.Done()
		res.eventLoop()
	}()

	go func() {
		res.wg.Wait()
		close(res.inputChan)
		close(res.outputChan)
	}()

	return res
}

func (p *Producer) WriteChan() chan<- *types.EventDTO {
	return p.inputChan
}

func (p *Producer) ReadChan() <-chan interface {
	Result() (*types.EventDTO, error)
} {
	return p.outputChan
}

func intToBytes(val int) []byte {
	res := make([]byte, 8)

	for i := range res {
		res[i] = byte(0xFF & (val >> 8 * i))
	}

	return res
}

func bytesToInt(b []byte) int {
	var res int

	if len(b) > 8 {
		b = b[0:8]
	}

	for i := range b {
		res |= int(b[i]) << 8 * i
	}

	return res
}

func marshalDto(ev *types.EventDTO) ([]byte, error) {
	if ev == nil {
		return nil, nil
	}

	eventProto := addrbook.Event{
		EventId:   ev.EventID[:],
		ContactId: ev.ContactID[:],
		Login:     ev.Login,
		Ts:        timestamppb.New(ev.Ts),
	}

	switch ev.Action {
	case types.ActionContactCreated:
		eventProto.Action = addrbook.Event_ContactCreated
	case types.ActionContactUpdated:
		eventProto.Action = addrbook.Event_ContactUpdated
	case types.ActionContactDeleted:
		eventProto.Action = addrbook.Event_ContactDeleted
	}

	res, err := grpc.Marshal(&eventProto)
	if err != nil {
		return nil, errors.Wrap(errors.ErrInternalError, "event serialize")
	}

	return res, nil
}

func (p *Producer) eventLoop() {
	for {
		var (
			ev *types.EventDTO
			ok bool
		)

		select {
		case ev, ok = <-p.inputChan:
		case <-p.ctx.Done():
		}

		if !ok {
			return
		} else if ev == nil {
			continue
		}

		key, headers := []byte(ev.Login), map[string][]byte{}
		data, err := marshalDto(ev)
		callback := p.makeCallback(ev)
		if err == nil {
			err = p.producer.ProduceAsync(p.ctx, topicNotifications, key, headers, data, callback)
		}

		if err != nil {
			callback(nil, err)
		}
	}
}

func (p *Producer) makeCallback(ev *types.EventDTO) kafka.MessageProduceHandler {
	return func(_ *kafka.ProducerMessage, err error) {
		p.outputChan <- resStruct{ev, err}
	}
}

func (rs resStruct) Result() (*types.EventDTO, error) {
	return rs.res, rs.err
}

type (
	NativeProducer = kafka.Producer

	Producer struct {
		producer *NativeProducer

		inputChan  chan *types.EventDTO
		outputChan chan interface {
			Result() (*types.EventDTO, error)
		}

		wg  sync.WaitGroup
		ctx context.Context
	}

	resStruct struct {
		res *types.EventDTO
		err error
	}
)

const (
	topicNotifications = "authenticator.notifications"

	channelsSize = 1024
)
