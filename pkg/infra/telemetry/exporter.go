package telemetry

import (
	"context"
	"fmt"
	"strings"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

func BuildGRPCExporter(ctx context.Context, options any) (sdktrace.SpanExporter, error) {
	opts := []otlptracegrpc.Option{
		otlptracegrpc.WithEndpoint("localhost:4317"),
	}
	res, err := otlptracegrpc.New(ctx, opts...)
	if err != nil {
		return nil, errs.NewCommonError("create gRPC exporter failed", err)
	}

	return res, nil
}

func BuildHTTPExporter(ctx context.Context, options any) (sdktrace.SpanExporter, error) {
	opts := []otlptracehttp.Option{
		otlptracehttp.WithEndpoint("localhost:4318"),
	}

	res, err := otlptracehttp.New(ctx, opts...)
	if err != nil {
		return nil, errs.NewCommonError("create http exporter failed", err)
	}

	return res, nil
}

func BuildStdoutExporter() (sdktrace.SpanExporter, error) {
	res, err := stdouttrace.New(
		stdouttrace.WithPrettyPrint(),
	)
	if err != nil {
		return nil, errs.NewCommonError("create stdout exporter failed", err)
	}

	return res, nil
}

func buildExporter(ctx context.Context, options *Options) (sdktrace.SpanExporter, error) {
	if utils.IsNil(ctx) {
		return nil, errs.NewInvalidArgumentError("ctx", "is required")
	}
	if utils.IsNil(options) {
		return nil, errs.NewInvalidArgumentError("options", "is required")
	}

	switch strings.TrimSpace(strings.ToLower(options.Exporter)) {
	case ExporterGRPC:
		return BuildGRPCExporter(ctx, nil)
	case ExporterHTTP:
		return BuildHTTPExporter(ctx, nil)
	case ExporterStdout:
		return BuildStdoutExporter()
	default:
		return nil, errs.NewCommonError(fmt.Sprintf("unknown telemetry exporter [%s]", options.Exporter), nil)
	}
}
