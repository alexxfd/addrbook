package metrics

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"tools/errors"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func Init(namespace, serviceName string) error {
	// TODO: вынести в конфиг и брать defaultHistogramPercentyles только, если там не задано
	histogramPercentyles := defaultHistogramPercentyles
	objectives := make(map[float64]float64, len(histogramPercentyles))

	for _, obj := range histogramPercentyles {
		if obj == 0 || obj > 99 {
			return errors.New(fmt.Sprintf("invalid percentile value: %d", obj))
		}

		objectives[float64(obj)/100.] = 0.001
	}

	if ln := len(objectives); ln < histogramMinQuantiliesNumber {
		return errors.New(fmt.Sprintf("too short percentile list: %d elements", ln))
	}

	res := new(workerImpl)

	res.registry = prometheus.NewRegistry()

	// HTTP
	labelsHttp := []string{labelCodeName, labelMethodName, labelPathName}
	res.httpIncomingReqTotalCount = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: namespace,
			Subsystem: serviceName,
			Name:      "incoming_requests_http_count",
			Help:      "Incoming HTTP-requests count",
		},
		labelsHttp[1:],
	)
	if err := res.registry.Register(res.httpIncomingReqTotalCount); err != nil {
		return err
	}

	res.httpIncomingReqErrorCount = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: namespace,
			Subsystem: serviceName,
			Name:      "incoming_requests_http_error_count",
			Help:      "Failed incoming HTTP-requests count",
		},
		labelsHttp,
	)
	if err := res.registry.Register(res.httpIncomingReqErrorCount); err != nil {
		return err
	}

	res.httpIncomingReqDurationSec = prometheus.NewSummaryVec(
		prometheus.SummaryOpts{
			Name:       "incoming_requests_http_duration",
			Namespace:  namespace,
			Subsystem:  serviceName,
			Objectives: objectives,
			MaxAge:     histogramMaxAge,
		},
		labelsHttp,
	)
	if err := res.registry.Register(res.httpIncomingReqDurationSec); err != nil {
		return err
	}

	// Kafka
	res.kafkaMsgTotalCount = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: namespace,
			Subsystem: serviceName,
			Name:      "kafka_messages_count",
			Help:      "Kafka messages count (produced or consumed)",
		},
		[]string{labelDirectionName, labelTopicName},
	)
	if err := res.registry.Register(res.kafkaMsgTotalCount); err != nil {
		return err
	}

	res.kafkaMsgErrorCount = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: namespace,
			Subsystem: serviceName,
			Name:      "kafka_messages_error_count",
			Help:      "Kafka failed messages count (produced or consumed)",
		},
		[]string{labelDirectionName, labelTopicName, labelErrorName},
	)
	if err := res.registry.Register(res.kafkaMsgTotalCount); err != nil {
		return err
	}

	// GRPC
	labelsGrpc := []string{labelCodeName, labelMethodName}
	res.grpcIncomingReqTotalCount = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: namespace,
			Subsystem: serviceName,
			Name:      "incoming_requests_grpc_count",
			Help:      "Incoming GRPC-requests count",
		},
		labelsGrpc[1:],
	)
	if err := res.registry.Register(res.grpcIncomingReqTotalCount); err != nil {
		return err
	}

	res.grpcIncomingReqErrorCount = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: namespace,
			Subsystem: serviceName,
			Name:      "incoming_requests_grpc_error_count",
			Help:      "Failed incoming GRPC-requests count",
		},
		labelsGrpc,
	)
	if err := res.registry.Register(res.grpcIncomingReqErrorCount); err != nil {
		return err
	}

	res.grpcIncomingReqDurationSec = prometheus.NewSummaryVec(
		prometheus.SummaryOpts{
			Name:       "incoming_requests_grpc_duration",
			Namespace:  namespace,
			Subsystem:  serviceName,
			Objectives: objectives,
			MaxAge:     histogramMaxAge,
		},
		labelsGrpc,
	)
	if err := res.registry.Register(res.grpcIncomingReqDurationSec); err != nil {
		return err
	}

	worker = res
	return nil
}

func (w workerImpl) HttpHandler() http.Handler {
	return promhttp.HandlerFor(
		w.registry,
		promhttp.HandlerOpts{
			ErrorHandling: promhttp.HTTPErrorOnError,
			Registry:      w.registry,
		},
	)
}

func (w workerImpl) HandleIncomingHttpRequest(method, path string, respCode int, duration time.Duration) {
	labels := prometheus.Labels{
		labelMethodName: method,
		labelPathName:   path,
	}
	w.httpIncomingReqTotalCount.With(labels).Inc()

	labels[labelCodeName] = strconv.FormatInt(int64(respCode), 10)
	w.httpIncomingReqDurationSec.With(labels).Observe(float64(duration.Truncate(time.Millisecond).Seconds()))

	if respCode < 100 || respCode >= 400 {
		w.httpIncomingReqErrorCount.With(labels).Inc()
	}
}

func (w workerImpl) HandleIncomingGrpcRequest(method string, respCode int, duration time.Duration) {
	labels := prometheus.Labels{
		labelMethodName: method,
	}
	w.grpcIncomingReqTotalCount.With(labels).Inc()

	labels[labelCodeName] = strconv.FormatInt(int64(respCode), 10)
	w.grpcIncomingReqDurationSec.With(labels).Observe(float64(duration.Truncate(time.Millisecond).Seconds()))

	if respCode > 0 {
		w.grpcIncomingReqErrorCount.With(labels).Inc()
	}
}

func (w workerImpl) HandleKafkaMessage(isConsumed bool, topic string, err error) {
	const (
		directionProduced = "produce"
		directionConsumed = "consume"
	)

	direction := directionProduced
	if isConsumed {
		direction = directionConsumed
	}

	labels := prometheus.Labels{labelDirectionName: direction, labelTopicName: topic}
	w.kafkaMsgTotalCount.With(labels).Inc()

	if err != nil {
		labels[labelErrorName] = errors.Cause(err).Error()
		w.kafkaMsgErrorCount.With(labels).Inc()
	}
}

type (
	workerImpl struct {
		registry *prometheus.Registry

		// Счётчик входящих HTTP-запросов
		httpIncomingReqTotalCount *prometheus.CounterVec

		// Счётчик входящих HTTP-запросов, завершившихся ошибкой
		httpIncomingReqErrorCount *prometheus.CounterVec

		// Длительность входящих HTTP-запросов
		httpIncomingReqDurationSec *prometheus.SummaryVec

		// Счётчик отправленных/полученных сообщений в kafka
		kafkaMsgTotalCount *prometheus.CounterVec

		// Счётчик ошибок отправки/получения сообщений в kafka
		kafkaMsgErrorCount *prometheus.CounterVec

		// Счётчик входящих GRPC-запросов
		grpcIncomingReqTotalCount *prometheus.CounterVec

		// Счётчик входящих GRPC-запросов, завершившихся ошибкой
		grpcIncomingReqErrorCount *prometheus.CounterVec

		// Длительность входящих GRPC-запросов
		grpcIncomingReqDurationSec *prometheus.SummaryVec
	}
)

var (
	defaultHistogramPercentyles = []uint8{50, 90, 99}
)

const (
	// TODO: вынести в конфиг
	histogramMaxAge = 1800 * time.Second

	histogramMinQuantiliesNumber = 3
)

const (
	labelPathName   = "path"
	labelCodeName   = "code"
	labelMethodName = "method"
	labelTopicName  = "topic"
	labelErrorName  = "error_message"

	labelDirectionName = "direction"
)
