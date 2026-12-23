package telemetry

import (
	"strings"
	"time"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// Поддерживаемые транспорты экспорта спанов OpenTelemetry.
const (
	ExporterGRPC   string = "grpc"
	ExporterHTTP   string = "http"
	ExporterStdout string = "stdout"
)

// Значения по умолчанию для [Options].
const (
	DefaultEnabled    bool          = false
	DefaultExporter   string        = ExporterGRPC
	DefaultEndpoint   string        = "localhost:4317"
	DefaultInsecure   bool          = false
	DefaultSampleRate float64       = 1.0
	DefaultTimeout    time.Duration = 5 * time.Second
)

// Options описывает параметры инициализации OpenTelemetry SDK без привязки к слою конфигурации.
type Options struct {
	Enabled     bool
	ServiceName string
	Exporter    string
	Endpoint    string
	Insecure    bool
	SampleRate  float64
	Timeout     time.Duration
}

// Option настраивает экземпляр [Options] перед запуском [SetupOTel].
type Option func(*Options)

// NewDefaultOptions возвращает [Options] со значениями по умолчанию.
func NewDefaultOptions() *Options {
	return &Options{
		Enabled:    DefaultEnabled,
		Exporter:   DefaultExporter,
		Endpoint:   DefaultEndpoint,
		Insecure:   DefaultInsecure,
		SampleRate: DefaultSampleRate,
		Timeout:    DefaultTimeout,
	}
}

// Validate проверяет согласованность параметров при включённой телеметрии.
func (o *Options) Validate() error {
	if utils.IsNil(o) || !o.Enabled {
		return nil
	}

	switch strings.ToLower(strings.TrimSpace(o.Exporter)) {
	case ExporterGRPC, ExporterHTTP:
		if strings.TrimSpace(o.Endpoint) == "" {
			return errs.NewConfigValidateError("telemetry", "endpoint", "must not be empty", nil)
		}
	case ExporterStdout:
	default:
		return errs.NewConfigValidateError("telemetry", "exporter", "must be one of: grpc, http, stdout", nil)
	}

	if strings.TrimSpace(o.ServiceName) == "" {
		return errs.NewConfigValidateError("telemetry", "service_name", "must not be empty", nil)
	}
	if !(o.SampleRate >= 0.0 && o.SampleRate <= 1.0) {
		return errs.NewConfigValidateError("telemetry", "sample_rate", "must be between 0.0 and 1.0", nil)
	}
	if o.Timeout < 0 {
		return errs.NewConfigValidateError("telemetry", "timeout", "must be greater or equal to 0", nil)
	}

	return nil
}

// WithEnabled включает или отключает сбор и экспорт спанов.
func WithEnabled(enabled bool) Option {
	return func(o *Options) {
		o.Enabled = enabled
	}
}

// WithServiceName задаёт значение атрибута service.name в ресурсе OpenTelemetry.
func WithServiceName(name string) Option {
	return func(o *Options) {
		o.ServiceName = name
	}
}

// WithExporter задаёт транспорт экспортера (grpc, http или stdout).
func WithExporter(exporter string) Option {
	return func(o *Options) {
		o.Exporter = exporter
	}
}

// WithEndpoint задаёт адрес OTLP-коллектора без схемы для транспортов grpc и http.
func WithEndpoint(endpoint string) Option {
	return func(o *Options) {
		o.Endpoint = endpoint
	}
}

// WithInsecure отключает TLS при подключении к OTLP-коллектору.
func WithInsecure(insecure bool) Option {
	return func(o *Options) {
		o.Insecure = insecure
	}
}

// WithSampleRate задаёт долю сэмплирования корневых спанов в диапазоне от 0.0 до 1.0.
func WithSampleRate(rate float64) Option {
	return func(o *Options) {
		o.SampleRate = rate
	}
}

// WithTimeout задаёт таймаут экспорта батча спанов.
func WithTimeout(timeout time.Duration) Option {
	return func(o *Options) {
		o.Timeout = timeout
	}
}
