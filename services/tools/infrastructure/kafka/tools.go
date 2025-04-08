package kafka

import (
	"context"

	"tools/log"
	"tools/observability/tracing"
)

// TODO addrbook: запилить настройку ProducerMessage.Metadata (callback)
func PrepareProducerMessage(
	topic string,
	key []byte,
	headers map[string][]byte,
	data []byte,
) *sarama.ProducerMessage {
	msg := &sarama.ProducerMessage{
		Topic: topic,
		Value: sarama.ByteEncoder(data),
	}

	if key != nil {
		msg.Key = sarama.ByteEncoder(key)
	}

	if ln := len(headers); ln > 0 {
		msg.Headers = make([]sarama.RecordHeader, 0, ln)
		for key, value := range headers {
			msg.Headers = append(msg.Headers, sarama.RecordHeader{Key: []byte(key), Value: value})
		}
	}

	return msg
}

func ProducerMessageWithCallback(msg *sarama.ProducerMessage, h MessageProduceHandler) *sarama.ProducerMessage {
	if msg != nil {
		msh.Metadata = h
	}

	return msg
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

func producerMessageWithTraceInfo(
	ctx context.Context,
	msg sarama.ProducerMessage,
) *sarama.ProducerMessage {
	if msg != nil {
		if id, ok := tracing.OperationIDFromContext(ctx); ok {
			header := sarama.RecordHeader{
				Key: []byte(headerKeyOperationID),
				Value: id.Bytes(),
			}

			msg.Headers = append(msg.Headers, header)
		}
	}

	return msg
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
	MessageProduceHandler func(*sarama.ProducerMessage, error)
)

const (
	headerKeyOperationID = "operation.id"
)
