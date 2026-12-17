package transport

import (
	"time"

	"github.com/ElfAstAhe/go-service-template/pkg/config"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
)

const (
	TemplateFlagGRPCKeepAliveTime                string = "%s-keep-alive-time"                  // CLI-флаг интервала пинга KeepAlive со стороны сервера
	TemplateFlagGRPCKeepAliveTimeout             string = "%s-keep-alive-timeout"               // CLI-флаг таймаута ожидания ответа на KeepAlive пинг
	TemplateFlagGRPCKeepAliveMinTime             string = "%s-keep-alive-min-time"              // CLI-флаг минимального интервала между пингами клиента
	TemplateFlagGRPCKeepAlivePermitWithoutStream string = "%s-keep-alive-permit-without-stream" // CLI-флаг разрешения клиентских пингов без активных стримов
)

const (
	TemplateKeyGRPCKeepAliveTime                string = "%s.keep_alive_time"
	TemplateKeyGRPCKeepAliveTimeout             string = "%s.keep_alive_timeout"
	TemplateKeyGRPCKeepAliveMinTime             string = "%s.keep_alive_min_time"
	TemplateKeyGRPCKeepAlivePermitWithoutStream string = "%s.keep_alive_permit_without_stream"
)

const (
	DefaultGRPCKeepAliveTime                time.Duration = 2 * time.Minute  // Интервал превентивной отправки пингов для проверки живой TCP-сессии
	DefaultGRPCKeepAliveTimeout             time.Duration = 20 * time.Second // Время ожидания ответа на пинг до принудительного дропа сокета
	DefaultGRPCKeepAliveMinTime             time.Duration = 30 * time.Second // Минимальный допустимый интервал клиентских пингов
	DefaultGRPCKeepAlivePermitWithoutStream bool          = true             // Разрешаем клиентские пинги при отсутствии активных стримов
)

type GRPCKeepAliveConfig struct {
	Time                time.Duration `mapstructure:"time" json:"time,omitempty" yaml:"time,omitempty" toml:"time,omitempty"`
	Timeout             time.Duration `mapstructure:"timeout" json:"timeout,omitempty" yaml:"timeout,omitempty" toml:"timeout,omitempty"`
	MinTime             time.Duration `mapstructure:"min_time" json:"min_time,omitempty" yaml:"min_time,omitempty" toml:"min_time,omitempty"`
	PermitWithoutStream bool          `mapstructure:"permit_without_stream" json:"permit_without_stream,omitempty" yaml:"permit_without_stream,omitempty" toml:"permit_without_stream,omitempty"`
}

func NewGRPCKeepAliveConfig(
	time time.Duration,
	timeout time.Duration,
	minTime time.Duration,
	permitWithoutStream bool,
) *GRPCKeepAliveConfig {
	return &GRPCKeepAliveConfig{
		Time:                time,
		Timeout:             timeout,
		MinTime:             minTime,
		PermitWithoutStream: permitWithoutStream,
	}
}

func NewDefaultGRPCKeepAliveConfig() *GRPCKeepAliveConfig {
	return NewGRPCKeepAliveConfig(
		DefaultGRPCKeepAliveTime,
		DefaultGRPCKeepAliveTimeout,
		DefaultGRPCKeepAliveMinTime,
		DefaultGRPCKeepAlivePermitWithoutStream,
	)
}

func (kas *GRPCKeepAliveConfig) Validate() error {
	if kas.Time < 0 {
		return errs.NewConfigValidateError("gRPC keep alive", "time", "must be greater or equal zero", nil)
	}
	if kas.Timeout < 0 {
		return errs.NewConfigValidateError("gRPC keep alive", "timeout", "must be greater or equal zero", nil)
	}
	if kas.MinTime < 0 {
		return errs.NewConfigValidateError("gRPC keep alive", "min_time", "must be greater or equal zero", nil)
	}

	return nil
}

func DefaultGRPCKeepAliveSettingsBuilder(keyPrefix, flagPrefix string) *config.SettingsBuilder {
	return config.NewSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeyGRPCKeepAliveTime, TemplateFlagGRPCKeepAliveTime, DefaultGRPCKeepAliveTime, "%s gRPC keep alive time").
		WithTemplated(TemplateKeyGRPCKeepAliveTimeout, TemplateFlagGRPCKeepAliveTimeout, DefaultGRPCKeepAliveTimeout, "%s gRPC keepalive timeout").
		WithTemplated(TemplateKeyGRPCKeepAliveMinTime, TemplateFlagGRPCKeepAliveMinTime, DefaultGRPCKeepAliveMinTime, "%s gRPC keepalive min time").
		WithTemplated(TemplateKeyGRPCKeepAlivePermitWithoutStream, TemplateFlagGRPCKeepAlivePermitWithoutStream, DefaultGRPCKeepAlivePermitWithoutStream, "%s gRPC keepalive permit without stream")
}

func FullGRPCKeepAliveSettingsBuilder(keyPrefix, flagPrefix string) *config.SettingsBuilder {
	return DefaultGRPCKeepAliveSettingsBuilder(keyPrefix, flagPrefix)
}
