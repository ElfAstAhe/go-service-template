package telemetry

import (
	"context"
	"errors"
	"sync"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.45.0"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"
)

// nopTraceProvider необходим для fallback, что бы не создавать каждый раз новый экземпляр при старте спана
var nopTracerProvider trace.TracerProvider = noop.NewTracerProvider()
var shutDownTracerProvider func(ctx context.Context) error = nopTelemetryShutdown
var mu sync.Mutex

func InitOTel(
	ctx context.Context,
	serviceName string,
	options ...Option,
) error {
	opts := NewDefaultOptions()
	for _, option := range options {
		option(opts)
	}
	if err := opts.Validate(); err != nil {
		return errs.NewCommonError("telemetry options validation failed", err)
	}

	// 0. Вкл/выкл
	if !opts.Enabled {
		return nil
	}
	// 1. Ресурс
	res, err := resource.New(ctx,
		resource.WithSchemaURL(semconv.SchemaURL),
		resource.WithFromEnv(),
		resource.WithTelemetrySDK(),
		resource.WithAttributes(semconv.ServiceNameKey.String(serviceName)),
	)
	if err != nil && !errors.Is(err, resource.ErrPartialResource) {
		return errs.NewCommonError("create trace resource description failed", err)
	}
	// 2. Экспортёр
	exporter, err := buildExporter(ctx, opts)
	if err != nil {
		return errs.NewCommonError("create trace exporter failed", err)
	}
	// 3. Провайдер
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(res),
		sdktrace.WithSampler(sdktrace.ParentBased(sdktrace.TraceIDRatioBased(opts.SampleRate))),
	)
	// 4. Настраиваем
	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	mu.Lock()
	defer mu.Unlock()
	shutDownTracerProvider = tp.Shutdown

	return nil
}

func ShutdownOTel(ctx context.Context) error {
	if utils.IsNil(ctx) {
		ctx = context.Background()
	}
	mu.Lock()
	defer mu.Unlock()

	return shutDownTracerProvider(ctx)
}

// nopTelemetryShutdown — no-op заглушка, возвращаемая при отключённой телеметрии.
func nopTelemetryShutdown(_ context.Context) error {
	return nil
}
