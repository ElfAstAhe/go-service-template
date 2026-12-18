package transport

import (
	"time"

	"github.com/ElfAstAhe/go-service-template/pkg/config"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
)

// CLI-флаги для настройки политики контроля клиентских KeepAlive-пингов gRPC-сервера.
const (
	TemplateFlagGRPCEnforcementPolicyMinTime             string = "%s-enf-pol-min-time"              // CLI-флаг минимального интервала между пингами клиента
	TemplateFlagGRPCEnforcementPolicyPermitWithoutStream string = "%s-enf-pol-permit-without-stream" // CLI-флаг разрешения клиентских пингов без активных стримов
)

// Строковые ключи Viper-маппинга для связывания параметров политики клиентских пингов gRPC-сервера.
const (
	TemplateKeyGRPCEnforcementPolicyMinTime             string = "%s.min_time"
	TemplateKeyGRPCEnforcementPolicyPermitWithoutStream string = "%s.permit_without_stream"
)

// Значения по умолчанию для политики контроля клиентских KeepAlive-пингов gRPC-сервера.
const (
	DefaultGRPCEnforcementPolicyMinTime             time.Duration = 30 * time.Second // Минимальный допустимый интервал клиентских пингов
	DefaultGRPCEnforcementPolicyPermitWithoutStream bool          = true             // Разрешаем клиентские пинги при отсутствии активных стримов
)

// GRPCEnforcementPolicyConfig инкапсулирует параметры политики контроля клиентских KeepAlive-проб
// на стороне gRPC-сервера (соответствует [google.golang.org/grpc/keepalive.EnforcementPolicy]).
// Защищает сервер от чрезмерно частых пингов (ping flood) со стороны клиентов.
type GRPCEnforcementPolicyConfig struct {
	MinTime             time.Duration `mapstructure:"min_time" json:"min_time,omitempty" yaml:"min_time,omitempty" toml:"min_time,omitempty"`
	PermitWithoutStream bool          `mapstructure:"permit_without_stream" json:"permit_without_stream,omitempty" yaml:"permit_without_stream,omitempty" toml:"permit_without_stream,omitempty"`
}

// NewGRPCEnforcementPolicyConfig создает экземпляр [GRPCEnforcementPolicyConfig] с заданными параметрами.
func NewGRPCEnforcementPolicyConfig(
	minTime time.Duration,
	permitWithoutStream bool,
) *GRPCEnforcementPolicyConfig {
	return &GRPCEnforcementPolicyConfig{
		MinTime:             minTime,
		PermitWithoutStream: permitWithoutStream,
	}
}

// NewDefaultGRPCEnforcementPolicyConfig создает экземпляр [GRPCEnforcementPolicyConfig] со значениями по умолчанию.
func NewDefaultGRPCEnforcementPolicyConfig() *GRPCEnforcementPolicyConfig {
	return NewGRPCEnforcementPolicyConfig(
		DefaultGRPCEnforcementPolicyMinTime,
		DefaultGRPCEnforcementPolicyPermitWithoutStream,
	)
}

// Validate проверяет корректность параметров политики клиентских пингов на этапе инициализации конфигурации.
// Возвращает ошибку валидации при отрицательном значении [GRPCEnforcementPolicyConfig.MinTime].
func (ep *GRPCEnforcementPolicyConfig) Validate() error {
	if ep.MinTime < 0 {
		return errs.NewConfigValidateError("gRPC enforcement policy", "min_time", "must be greater or equal zero", nil)
	}

	return nil
}

// DefaultGRPCEnforcementPolicySettingsBuilder возвращает [config.SettingsBuilder] с базовыми настройками
// политики клиентских KeepAlive-пингов для gRPC-сервера.
func DefaultGRPCEnforcementPolicySettingsBuilder(keyPrefix, flagPrefix string) *config.SettingsBuilder {
	return config.NewSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeyGRPCEnforcementPolicyMinTime, TemplateFlagGRPCEnforcementPolicyMinTime, DefaultGRPCEnforcementPolicyMinTime, "%s gRPC enforcement policy min time").
		WithTemplated(TemplateKeyGRPCEnforcementPolicyPermitWithoutStream, TemplateFlagGRPCEnforcementPolicyPermitWithoutStream, DefaultGRPCEnforcementPolicyPermitWithoutStream, "%s gRPC enforcement policy permit without stream")
}

// FullGRPCEnforcementPolicySettingsBuilder возвращает [config.SettingsBuilder] с полным набором настроек
// политики клиентских KeepAlive-пингов для gRPC-сервера.
func FullGRPCEnforcementPolicySettingsBuilder(keyPrefix, flagPrefix string) *config.SettingsBuilder {
	return DefaultGRPCEnforcementPolicySettingsBuilder(keyPrefix, flagPrefix)
}
