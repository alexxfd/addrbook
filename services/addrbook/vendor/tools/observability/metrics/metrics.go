package metrics

import (
	"net/http"
	"time"
)

func HandleIncomingHttpRequest(method, path string, respCode int, duration time.Duration) {
	worker.HandleIncomingHttpRequest(method, path, respCode, duration)
}

func HandleKafkaMessage(isConsumed bool, topic string, err error) {
	worker.HandleKafkaMessage(isConsumed, topic, err)
}

func HandleIncomingGrpcRequest(method string, respCode int, duration time.Duration) {
	worker.HandleIncomingGrpcRequest(method, respCode, duration)
}

func HttpHandler() http.Handler {
	return worker.HttpHandler()
}

var (
	worker Worker = workerImplNoop{}
)

type (
	// Обработчик "общих" метрик
	Worker interface {
		HttpHandler() http.Handler

		HandleIncomingHttpRequest(method, path string, respCode int, duration time.Duration)
		HandleIncomingGrpcRequest(method string, respCode int, duration time.Duration)
		HandleKafkaMessage(isConsumed bool, topic string, err error)
		// TODO addrbook: ? добавить метрику неудачных отправок сообщений ?
	}
)
