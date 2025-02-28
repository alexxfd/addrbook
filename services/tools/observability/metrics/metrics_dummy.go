package metrics

import (
	"net/http"
	"time"
)

func (workerImplNoop) HttpHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotImplemented)
	})
}

func (workerImplNoop) HandleIncomingHttpRequest(method, path string, respCode int, duration time.Duration) {
}

func (workerImplNoop) HandleKafkaMessage(isConsumed bool, topic string) {}

type (
	workerImplNoop struct{}
)
