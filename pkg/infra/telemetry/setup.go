package telemetry

import (
	"context"
	"errors"
	"strings"

	"github.com/ElfAstAhe/go-service-template/pkg/config"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.9.0"
)

func InitOTel(
	ctx context.Context,
	serviceName string,
	options ...Option,
) (func(ctx context.Context) error, error) {
	opts := NewDefaultOptions()
	for _, option := range options {
		option(opts)
	}
	if err := opts.Validate(); err != nil {
		return nil, errs.NewCommonError("telemetry options validation failed", err)
	}

	// 0. Вкл/выкл
	if !opts.Enabled {
		return nopTelemetryShutdown, nil
	}
	// 1. Ресурс
	res, err := resource.New(ctx,
		resource.WithSchemaURL(semconv.SchemaURL),
		resource.WithFromEnv(),
		resource.WithTelemetrySDK(),
		resource.WithAttributes(semconv.ServiceNameKey.String(serviceName)),
	)
	if err != nil && !errors.Is(err, resource.ErrPartialResource) {
		return nil, errs.NewCommonError("create trace resource description failed", err)
	}
	// 2. Экспортёр
	exporter, err := buildExporter(opts)
	if err != nil {
		return nil, errs.NewCommonError("create trace exporter failed", err)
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

	return tp.Shutdown, nil
}

func buildExporter(options *Options) (*otlptrace.Exporter, error) {
	// ToDo: implement

	return nil, nil
}

func buildGRPCExporter(options *Options) (*otlptrace.Exporter, error) {
	grpcOpts := []otlptracegrpc.Option{
		otlptracegrpc.WithEndpoint(options.Endpoint),
	}
	if options.Insecure {
		grpcOpts = append(grpcOpts, otlptracegrpc.WithInsecure())
	}
}

// SetupOTel2 инициализирует OpenTelemetry SDK: собирает ресурс сервиса, OTLP gRPC-экспортер,
// настраивает сэмплинг и регистрирует глобальные провайдеры трассировки и пропагации контекста.
//
// Возвращает функцию shutdown для сброса накопленных спанов и освобождения ресурсов при остановке.
func SetupOTel2(ctx context.Context, serviceName string, cfg *config.TelemetryConfig) (func(context.Context) error, error) {
	if utils.IsNil(cfg) || !cfg.Enabled {
		return nopTelemetryShutdown, nil
	}
	if utils.IsNil(ctx) {
		ctx = context.Background()
	}

	res, err := resource.New(ctx,
		resource.WithSchemaURL(semconv.SchemaURL),
		resource.WithFromEnv(),
		resource.WithTelemetrySDK(),
		resource.WithAttributes(
			semconv.ServiceNameKey.String(cfg.ServiceName),
		),
	)
	if err != nil && !errors.Is(err, resource.ErrPartialResource) {
		return nil, errs.NewCommonError("create trace resource description failed", err)
	}

	opts := []otlptracegrpc.Option{
		otlptracegrpc.WithInsecure(),
	}
	if endpoint := strings.TrimSpace(cfg.ExporterEndpoint); endpoint != "" {
		opts = append(opts, otlptracegrpc.WithEndpoint(endpoint))
	}

	exporter, err := otlptracegrpc.New(ctx, opts...)
	if err != nil {
		return nil, errs.NewCommonError("create trace exporter failed", err)
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(res),
		sdktrace.WithSampler(sdktrace.ParentBased(sdktrace.TraceIDRatioBased(cfg.SampleRate))),
	)

	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	return tp.Shutdown, nil
}

// nopTelemetryShutdown — no-op заглушка, возвращаемая при отключённой телеметрии.
func nopTelemetryShutdown(_ context.Context) error {
	return nil
}
