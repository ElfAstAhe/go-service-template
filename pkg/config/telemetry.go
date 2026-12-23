package config

import (
	"strings"
	"time"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// Поддерживаемые протоколы экспорта спанов OpenTelemetry.
const (
	TelemetryExporterGRPC   string = "grpc"
	TelemetryExporterHTTP   string = "http"
	TelemetryExporterStdout string = "stdout"
)

// CLI-флаги подсистемы сквозного распределенного сбора трассировок (Telemetry / OpenTelemetry).
const (
	TemplateFlagTelemetryEnabled          string = "%s-telemetry"         // CLI-флаг глобальной активации экспорта спанов телеметрии
	TemplateFlagTelemetryExporter         string = "%s-exporter"          // CLI-флаг протокола экспортера (grpc, http, stdout)
	TemplateFlagTelemetryExporterEndpoint string = "%s-exporter-endpoint" // CLI-флаг адреса OTLP коллектора телеметрии (gRPC/HTTP)
	TemplateFlagTelemetryInsecure         string = "%s-insecure"          // CLI-флаг отключения TLS для OTLP экспортера
	TemplateFlagTelemetrySampleRate       string = "%s-sample-rate"       // CLI-флаг коэффициента семплирования трассировок (0.0 до 1.0)
	TemplateFlagTelemetryTimeout          string = "%s-timeout"           // CLI-флаг сетевого таймаута экспортера телеметрии
)

// Строковые ключи Viper-маппинга для подсистемы сбора OpenTelemetry распределенных трассировок.
const (
	TemplateKeyTelemetryEnabled          string = "%s.enabled"
	TemplateKeyTelemetryExporter         string = "%s.exporter"
	TemplateKeyTelemetryExporterEndpoint string = "%s.exporter_endpoint"
	TemplateKeyTelemetryInsecure         string = "%s.insecure"
	TemplateKeyTelemetrySampleRate       string = "%s.sample_rate"
	TemplateKeyTelemetryTimeout          string = "%s.timeout"
)

// Настройки по умолчанию для подсистемы сквозной распределенной трассировки OpenTelemetry.
const (
	DefaultTelemetryEnabled          bool          = false                 // По умолчанию сбор спанов отключен во избежание оверхеда в dev-среде
	DefaultTelemetryExporter         string        = TelemetryExporterGRPC // Протокол экспорта по умолчанию
	DefaultTelemetryExporterEndpoint string        = "localhost:4317"      // Стандартный gRPC порт OTLP коллектора (для HTTP обычно localhost:4318)
	DefaultTelemetryInsecure         bool          = false                 // По умолчанию TLS включен
	DefaultTelemetrySampleRate       float64       = 1.0                   // Коэффициент семплирования 1.0 означает сбор 100% трассировок
	DefaultTelemetryTimeout          time.Duration = 5 * time.Second       // Порог ожидания при отправке батча спанов в коллектор
)

// TelemetryConfig инкапсулирует конфигурационные параметры подсистемы распределенной
// трассировки OpenTelemetry (OTel), управляя экспортом спанов в коллекторы (Jaeger, Tempo) или консоль.
type TelemetryConfig struct {
	// Enabled — глобальный флаг активации сбора и отправки трассировок.
	Enabled bool `mapstructure:"enabled" json:"enabled,omitempty" yaml:"enabled,omitempty" toml:"enabled,omitempty"`
	// Exporter — транспорт экспорта спанов ("grpc", "http" или "stdout").
	Exporter string `mapstructure:"exporter" json:"exporter,omitempty" yaml:"exporter,omitempty" toml:"exporter,omitempty"`
	// ExporterEndpoint — сетевой адрес OTLP коллектора без схемы (например, "localhost:4317" или "localhost:4318").
	ExporterEndpoint string `mapstructure:"exporter_endpoint" json:"exporter_endpoint,omitempty" yaml:"exporter_endpoint,omitempty" toml:"exporter_endpoint,omitempty"`
	// Insecure — отключает TLS при подключении к OTLP коллектору.
	Insecure bool `mapstructure:"insecure" json:"insecure,omitempty" yaml:"insecure,omitempty" toml:"insecure,omitempty"`
	// SampleRate — коэффициент сэмплирования трассировок (строго от 0.0 до 1.0).
	SampleRate float64 `mapstructure:"sample_rate" json:"sample_rate,omitempty" yaml:"sample_rate,omitempty" toml:"sample_rate,omitempty"`
	// Timeout — таймаут операции экспорта батча спанов.
	Timeout time.Duration `mapstructure:"timeout" json:"timeout,omitempty" yaml:"timeout,omitempty" toml:"timeout,omitempty"`
}

// NewTelemetryConfig — фабричный конструктор конфигурации подсистемы телеметрии.
func NewTelemetryConfig(
	enabled bool,
	exporter string,
	exporterEndpoint string,
	insecure bool,
	sampleRate float64,
	timeout time.Duration,
) *TelemetryConfig {
	return &TelemetryConfig{
		Enabled:          enabled,
		Exporter:         exporter,
		ExporterEndpoint: exporterEndpoint,
		Insecure:         insecure,
		SampleRate:       sampleRate,
		Timeout:          timeout,
	}
}

// NewDefaultTelemetryConfig собирает конфигурацию по умолчанию, наполняя её системными дефолтами фреймворка.
func NewDefaultTelemetryConfig() *TelemetryConfig {
	return NewTelemetryConfig(
		DefaultTelemetryEnabled,
		DefaultTelemetryExporter,
		DefaultTelemetryExporterEndpoint,
		DefaultTelemetryInsecure,
		DefaultTelemetrySampleRate,
		DefaultTelemetryTimeout,
	)
}

// Validate проверяет параметры OpenTelemetry на этапе запуска приложения.
func (tc *TelemetryConfig) Validate() error {
	if utils.IsNil(tc) || !tc.Enabled {
		return nil
	}
	switch strings.ToLower(strings.TrimSpace(tc.Exporter)) {
	case TelemetryExporterGRPC, TelemetryExporterHTTP:
		if strings.TrimSpace(tc.ExporterEndpoint) == "" {
			return errs.NewConfigValidateError("telemetry", "exporter_endpoint", "must not be empty", nil)
		}
	case TelemetryExporterStdout:
	default:
		return errs.NewConfigValidateError("telemetry", "exporter", "must be one of: grpc, http, stdout", nil)
	}
	if !(tc.SampleRate >= 0.0 && tc.SampleRate <= 1.0) {
		return errs.NewConfigValidateError("telemetry", "sample_rate", "must be between 0.0 and 1.0", nil)
	}
	if tc.Timeout < 0 {
		return errs.NewConfigValidateError("telemetry", "timeout", "must be greater or equal to 0", nil)
	}

	return nil
}

// DefaultTelemetrySettingsBuilder регистрирует базовый набор ключей и CLI-флагов
// для конфигурации подсистемы телеметрии с заданными префиксами.
func DefaultTelemetrySettingsBuilder(keyPrefix, flagPrefix string) *SettingsBuilder {
	return NewSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeyTelemetryEnabled, TemplateFlagTelemetryEnabled, DefaultTelemetryEnabled, "%s enable telemetry").
		WithTemplated(TemplateKeyTelemetryExporter, TemplateFlagTelemetryExporter, DefaultTelemetryExporter, "%s exporter (grpc, http, stdout)").
		WithTemplated(TemplateKeyTelemetryExporterEndpoint, TemplateFlagTelemetryExporterEndpoint, DefaultTelemetryExporterEndpoint, "%s exporter endpoint").
		WithTemplated(TemplateKeyTelemetryInsecure, TemplateFlagTelemetryInsecure, DefaultTelemetryInsecure, "%s disable TLS for OTLP exporter").
		WithTemplated(TemplateKeyTelemetrySampleRate, TemplateFlagTelemetrySampleRate, DefaultTelemetrySampleRate, "%s sample rate").
		WithTemplated(TemplateKeyTelemetryTimeout, TemplateFlagTelemetryTimeout, DefaultTelemetryTimeout, "%s timeout")
}

// FullTelemetrySettingsBuilder регистрирует полный набор ключей и CLI-флагов
// для конфигурации подсистемы телеметрии с заданными префиксами.
func FullTelemetrySettingsBuilder(keyPrefix, flagPrefix string) *SettingsBuilder {
	return DefaultTelemetrySettingsBuilder(keyPrefix, flagPrefix)
}
