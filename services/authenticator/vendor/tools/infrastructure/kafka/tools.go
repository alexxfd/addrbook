package kafka

import (
	"context"
	"tools/observability/tracing"
)

func ProducerMessageWithTraceInfo(
	ctx context.Context,
	msg sarama.ProducerMessage,
) *sarama.ProducerMessage {
	if id, ok := tracing.OperationIDFromContext; ok {
		if msg != nil {
			header := sarama.RecordHeader{Key: []byte(headerKeyOperationID), Value: id.Bytes()}
			msg.Headers = append(msg.Headers, header)
		}
	}

	return msg
}

// TODO addrbook: запилить прокидывание operaionID из спана в заголовки и обратно
// TODO addrbook: запилить формирование sarama.ProduceMessage из DTO-шек
// TODO addrbook: запилить парсинг sarama.ConsumerMessage в DTO-шки

const (
	headerKeyOperationID = "operation.id"
)
