package config

import (
	"strings"

	"github.com/ElfAstAhe/go-service-template/pkg/config"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
)

// Шаблоны CLI-флагов для настройки консольного стока zap.
const (
	TemplateFlagZapConsoleLogEnabled     string = "%s-con-log"
	TemplateFlagZapConsoleLogLevel       string = "%s-con-log-level"
	TemplateFlagZapConsoleLogEncoder     string = "%s-con-log-encoder"
	TemplateFlagZapConsoleLogTimeEncoder string = "%s-con-log-time-encoder"
	TemplateFlagZapConsoleLogColored     string = "%s-con-log-colored"
)

// Шаблоны ключей конфигурации для настройки консольного стока zap.
const (
	TemplateKeyZapConsoleLogEnabled     string = "%s.enabled"
	TemplateKeyZapConsoleLogLevel       string = "%s.level"
	TemplateKeyZapConsoleLogEncoder     string = "%s.encoder"
	TemplateKeyZapConsoleLogTimeEncoder string = "%s.time_encoder"
	TemplateKeyZapConsoleLogColored     string = "%s.colored"
)

// Значения по умолчанию для консольного стока zap.
const (
	DefaultZapConsoleLogEnabled     bool   = true
	DefaultZapConsoleLogLevel       string = "info"
	DefaultZapConsoleLogEncoder     string = "default"
	DefaultZapConsoleLogTimeEncoder string = "DEFAULT"
	DefaultZapConsoleLogColored     bool   = true
)

// ZapConsoleLogConfig определяет конфигурацию консольного приёмника логов (stdout/stderr) для zap.
type ZapConsoleLogConfig struct {
	Enabled     bool   `mapstructure:"enabled" json:"enabled,omitempty" yaml:"enabled,omitempty" toml:"enabled,omitempty"`
	Level       string `mapstructure:"level" json:"level,omitempty" yaml:"level,omitempty" toml:"level,omitempty"`
	Encoder     string `mapstructure:"encoder" json:"encoder,omitempty" yaml:"encoder,omitempty" toml:"encoder,omitempty"`
	TimeEncoder string `mapstructure:"time_encoder" json:"time_encoder,omitempty" yaml:"time_encoder,omitempty" toml:"time_encoder,omitempty"`
	Colored     bool   `mapstructure:"colored" json:"colored,omitempty" yaml:"colored,omitempty" toml:"colored,omitempty"`
}

// NewZapConsoleLogConfig создаёт экземпляр [ZapConsoleLogConfig] с явно заданными параметрами.
func NewZapConsoleLogConfig(
	enabled bool,
	level string,
	encoder string,
	timeEncoder string,
	colored bool,
) *ZapConsoleLogConfig {
	return &ZapConsoleLogConfig{
		Enabled:     enabled,
		Level:       level,
		Encoder:     encoder,
		TimeEncoder: timeEncoder,
		Colored:     colored,
	}
}

// NewDefaultZapConsoleLogConfig создаёт экземпляр [ZapConsoleLogConfig], заполненный значениями по умолчанию.
func NewDefaultZapConsoleLogConfig() *ZapConsoleLogConfig {
	return NewZapConsoleLogConfig(
		DefaultZapConsoleLogEnabled,
		DefaultZapConsoleLogLevel,
		DefaultZapConsoleLogEncoder,
		DefaultZapConsoleLogTimeEncoder,
		DefaultZapConsoleLogColored,
	)
}

// Validate проверяет корректность параметров консольного приёмника логов, если он включён.
func (zcl *ZapConsoleLogConfig) Validate() error {
	if !zcl.Enabled {
		return nil
	}
	if strings.TrimSpace(zcl.Level) == "" {
		return errs.NewConfigValidateError("zap console log", "level", "is required", nil)
	}
	if strings.TrimSpace(zcl.Encoder) == "" {
		return errs.NewConfigValidateError("zap console log", "encoder", "is required", nil)
	}
	if strings.TrimSpace(zcl.TimeEncoder) == "" {
		return errs.NewConfigValidateError("zap console log", "time_encoder", "is required", nil)
	}

	return nil
}

// DefaultZapConsoleLogSettingsBuilder регистрирует базовый набор ключей и CLI-флагов
// для конфигурации консольного стока zap с заданными префиксами.
func DefaultZapConsoleLogSettingsBuilder(keyPrefix, flagPrefix string) *config.SettingsBuilder {
	return config.NewSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeyZapConsoleLogEnabled, TemplateFlagZapConsoleLogEnabled, DefaultZapConsoleLogEnabled, "%s log enabled").
		WithTemplated(TemplateKeyZapConsoleLogLevel, TemplateFlagZapConsoleLogLevel, DefaultZapConsoleLogLevel, "%s log level").
		WithTemplated(TemplateKeyZapConsoleLogEncoder, TemplateFlagZapConsoleLogEncoder, DefaultZapConsoleLogEncoder, "%s log encoder").
		WithTemplated(TemplateKeyZapConsoleLogTimeEncoder, TemplateFlagZapConsoleLogTimeEncoder, DefaultZapConsoleLogTimeEncoder, "%s log time encoder").
		WithTemplated(TemplateKeyZapConsoleLogColored, TemplateFlagZapConsoleLogColored, DefaultZapConsoleLogColored, "%s colored log")
}

// FullZapConsoleLogSettingsBuilder регистрирует полный набор ключей и CLI-флагов
// для конфигурации консольного стока zap с заданными префиксами.
func FullZapConsoleLogSettingsBuilder(keyPrefix, flagPrefix string) *config.SettingsBuilder {
	return DefaultZapConsoleLogSettingsBuilder(keyPrefix, flagPrefix)
}
