package tracing

import (
	"context"

	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/sdk/resource"
	traceSdk "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.4.0"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"
)

// TODO: придумать теги всего трейса (хранить в контексте и по ним искать спаны): например, ID операции

func AddTagsToSpan(ctx context.Context, attributes map[string]interface{}) {
	trace.SpanFromContext(ctx).SetAttributes(mapToKeyValue(attributes)...)
}

func AddEventToSpan(ctx context.Context, msg string, attributes map[string]interface{}) {
	// TODO: ? WithTimestamp(time.Now()) ?
	trace.SpanFromContext(ctx).AddEvent(msg, trace.WithAttributes(mapToKeyValue(attributes)...))
}

func AddErrorToSpan(ctx context.Context, err error, attributes map[string]interface{}) {
	// TODO: ? WithTimestamp(time.Now()) ?
	trace.SpanFromContext(ctx).RecordError(err, trace.WithAttributes(mapToKeyValue(attributes)...))
}

func SpanWrap(
	ctx context.Context,
	spanName string,
	handler func(context.Context) error,
	opts ...SpanOption,
) (err error) {
	cfg := spanConfig{}
	for _, opt := range opts {
		opt(&cfg)
	}

	// TODO: ? заиспользовать WithInstrumentationAttributes/ WithInstrumentationVersion ?
	tracer := tracerProvider.Tracer(defaultTracerName)
	ctx, span := tracer.Start(ctx, spanName, cfg.getStartOptions()...)

	if operationID, ok := OperationIDFromContext(ctx); ok || cfg.operationID != nil {
		if cfg.operationID != nil {
			operationID = *cfg.operationID
			ctx = ContextWithOperationID(ctx, operationID)
		}

		span.SetAttributes(operationID.asAttribute())
	}

	defer func() {
		if err == nil {
			span.SetStatus(codes.Ok, "")
		} else {
			span.SetStatus(codes.Error, err.Error())
		}
		span.End()
	}()

	return handler(ctx)
}

func InitTracerProvider(ctx context.Context, host, serviceName string) error {
	exporter, err := otlptrace.New(
		ctx,
		otlptracehttp.NewClient(
			otlptracehttp.WithEndpoint(host),
			otlptracehttp.WithInsecure(),
		),
	)
	if err != nil {
		return err
	}

	tracerProvider = traceSdk.NewTracerProvider(
		traceSdk.WithSyncer(exporter),
		// TODO: выпилить или раскомментить
		// traceSdk.WithBatcher(
		// 	exporter,
		// 	traceSdk.WithMaxExportBatchSize(traceSdk.DefaultMaxExportBatchSize),
		// 	traceSdk.WithBatchTimeout(traceSdk.DefaultScheduleDelay*time.Millisecond),
		// 	traceSdk.WithMaxExportBatchSize(traceSdk.DefaultMaxExportBatchSize),
		// ),

		// Выставляет имя сервиса
		traceSdk.WithResource(
			// TODO: выпилить или раскомментить
			// resource.NewWithAttributes(
			// 	semconv.SchemaURL,
			// 	semconv.ServiceNameKey.String(serviceName),
			// ),
			resource.NewSchemaless(semconv.ServiceNameKey.String(serviceName)),
		),
	)

	return nil
}

// Пока пригодится только для автосгенерённого кода сваггера
func GetNativeTraceProvider() trace.TracerProvider {
	return tracerProvider
}

var (
	tracerProvider trace.TracerProvider = noop.NewTracerProvider()
)

const (
	defaultTracerName = "default_tracer"
)
