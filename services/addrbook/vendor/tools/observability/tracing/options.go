package tracing

import (
	"fmt"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

func WithOperationID(id OperationID) SpanOption {
	return func(cfg *spanConfig) {
		cfg.operationID = &id
	}
}

func WithSpanKind(kind spanKind) SpanOption {
	return func(cfg *spanConfig) {
		cfg.kind = kind
	}
}

func WithNewRoot() SpanOption {
	return func(cfg *spanConfig) {
		cfg.isRoot = true
	}
}

func (cfg spanConfig) getStartOptions() []trace.SpanStartOption {
	res := make([]trace.SpanStartOption, 0, 2)

	if cfg.kind != spanKindUnknown {
		res = append(res, trace.WithSpanKind(trace.SpanKind(cfg.kind)))
	}

	if cfg.isRoot {
		res = append(res, trace.WithNewRoot())
	}

	return res
}

func mapToKeyValue(attrs map[string]interface{}) []attribute.KeyValue {
	res := make([]attribute.KeyValue, 0, len(attrs))

	for name, value := range attrs {
		res = append(res, makeKeyValue(name, value))
	}

	return res
}

func makeKeyValue(name string, value interface{}) attribute.KeyValue {
	key := attribute.Key(name)
	switch v := value.(type) {
	case bool:
		return key.Bool(v)
	case int:
		return key.Int(v)
	case uint:
		return key.Int64(int64(v))
	case int8:
		return key.Int(int(v))
	case uint8:
		return key.Int(int(v))
	case int16:
		return key.Int(int(v))
	case uint16:
		return key.Int(int(v))
	case int32:
		return key.Int(int(v))
	case uint32:
		return key.Int64(int64(v))
	case int64:
		return key.Int64(int64(v))
	case uint64:
		return key.Int64(int64(v))
	case float32:
		return key.Float64(float64(v))
	case float64:
		return key.Float64(v)
	case string:
		return key.String(v)
	case fmt.Stringer:
		return key.String(v.String())
	case error:
		return key.String(v.Error())
		// TODO: ? запилить slice-ы ?
	}

	return key.String(fmt.Sprintf("%v", value))
}

type (
	SpanOption func(*spanConfig)

	spanKind trace.SpanKind

	spanConfig struct {
		kind   spanKind
		isRoot bool

		operationID *OperationID
	}
)

const (
	spanKindUnknown spanKind = 0

	SpanKindInternal = spanKind(trace.SpanKindInternal)
	SpanKindServer   = spanKind(trace.SpanKindServer)
	SpanKindClient   = spanKind(trace.SpanKindClient)
	SpanKindProducer = spanKind(trace.SpanKindProducer)
	SpanKindConsumer = spanKind(trace.SpanKindConsumer)
)
