package kafka

import (
	"context"

	"tools/log"
	"tools/observability/tracing"
)

func PrepareProducerMessage(
	ctx context.Context,
	topic string,
	key []byte,
	headers map[string][]byte,
	data []byte,
	callback MessageProduceHandler,
) *ProducerMessage {
	msg := &sarama.ProducerMessage{
		Topic: topic,
		Value: sarama.ByteEncoder(data),
	}

	if key != nil {
		msg.Key = sarama.ByteEncoder(key)
	}

	msg.Headers = make([]sarama.RecordHeader, 0, len(headers) + 1)
	if header := getOperationIdHeader(ctx); header != nil {
		msg.Headers = append(msg.Headers, *header)
	}
	for key, value := range headers {
		msg.Headers = append(msg.Headers, sarama.RecordHeader{Key: []byte(key), Value: value})
	}

	if callback != nil {
		msg.Metadata = callback
	}

	return msg
}

func producerMessageWithCallback(msg *sarama.ProducerMessage, h MessageProduceHandler) *sarama.ProducerMessage {
	if msg != nil {
		msg.Metadata = h
	}

	return msg
}

func producerMessagesWithTraceInfo(
	ctx context.Context,
	msg ...*sarama.ProducerMessage,
) []*sarama.ProducerMessage {
	if header := getOperationIdHeader(ctx); header != nil {
		for _, msg := range msgs {
			if msg != nil {
				msg.Headers = append(msg.Headers, *header)
			}
		}
	}

	return msgs
}

func getOperationIdHeader(ctx context.Context) *sarama.RecordHeader {
	if id, ok := tracing.OperationIDFromContext(ctx); ok {
		return &sarama.RecordHeader{
			Key: []byte(headerKeyOperationID),
			Value: id.Bytes(),
		}
	}

	return nil
}

func traceInfoFromConsumerMessage(
	ctx context.Context,
	msg *sarama.ConsumerMessage,
) context.Context {
	if msg != nil {
		for _, header := range msg.Headers {
			if header != nil && string(header.Key) == headerKeyOperationID {
				var id tracing.OperationID
				if err := id.FromBytes(header.Value); err == nil {
					return tracing.ContextWithOperationID(ctx, id)
				} else {
					log.Errorf("invalid operation ID (length %d) in incoming kafka message", len(header.Value))
				}
			}
		}
	}

	return ctx
}

// TODO addrbook: запилить формирование sarama.ProduceMessage из DTO-шек
// TODO addrbook: запилить парсинг sarama.ConsumerMessage в DTO-шки
// TODO addrbook: запилить формирование ProducerMessage.Metadata (callback для отправки в канал и не только)

type (
	ProducerMessage = sarama.ProducerMessage

	MessageProduceHandler func(*ProducerMessage, error)
)

const (
	headerKeyOperationID = "operation.id"
)
