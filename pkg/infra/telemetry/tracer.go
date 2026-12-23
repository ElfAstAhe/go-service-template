package telemetry

import (
	"context"
	"strings"

	"github.com/ElfAstAhe/go-service-template/pkg/utils"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"
)

// Tracer оборачивает именованный [trace.Tracer] OpenTelemetry для встраивания в компоненты.
type Tracer struct {
	name   string
	tracer trace.Tracer
}

// NewTracer создаёт [Tracer] на базе глобального провайдера [otel.GetTracerProvider].
func NewTracer(name string) *Tracer {
	return &Tracer{
		name:   name,
		tracer: otel.GetTracerProvider().Tracer(name),
	}
}

// Start открывает новый спан с именем name в контексте ctx.
func (t *Tracer) Start(ctx context.Context, name string, opts ...trace.SpanStartOption) (context.Context, trace.Span) {
	if utils.IsNil(ctx) {
		ctx = context.Background()
	}
	if utils.IsNil(t) || utils.IsNil(t.tracer) {
		return noop.NewTracerProvider().Tracer("").Start(ctx, name, opts...)
	}

	return t.tracer.Start(ctx, name, opts...)
}

// RecordError фиксирует событие event (если задано), ошибку err и статус [codes.Error] на span.
func (t *Tracer) RecordError(span trace.Span, event string, err error) {
	if utils.IsNil(span) || utils.IsNil(err) {
		return
	}
	trimmedEvent := strings.TrimSpace(event)
	if trimmedEvent != "" {
		span.AddEvent(trimmedEvent)
	}
	span.RecordError(err)
	span.SetStatus(codes.Error, err.Error())
}

// Name возвращает имя области видимости трейсера.
func (t *Tracer) Name() string {
	if utils.IsNil(t) {
		return ""
	}

	return t.name
}
