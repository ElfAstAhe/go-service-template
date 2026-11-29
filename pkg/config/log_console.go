package config

import (
	"strings"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
)

// CLI-флаги подсистемы структурированного логирования.
const (
	TemplateFlagLogConsoleEnabled string = "%s-cons-log"
	TemplateFlagLogConsoleLevel   string = "%s-cons-level"
	TemplateFlagLogConsoleFormat  string = "%s-cons-format"
	TemplateFlagLogConsoleColored string = "%s-cons-colored"
)

// Строковые ключи Viper-маппинга для иерархического связывания параметров логирования.
const (
	TemplateKeyLogConsoleEnabled string = "%s.enabled"
	TemplateKeyLogConsoleLevel   string = "%s.level"
	TemplateKeyLogConsoleFormat  string = "%s.format"
	TemplateKeyLogConsoleColored string = "%s.colored"
)

// Настройки по умолчанию для подсистемы логирования.
const (
	DefaultLogConsoleEnabled bool   = true      // Признак включения логирования
	DefaultLogConsoleLevel   string = "info"    // Базовый уровень фильтрации логов фреймворка
	DefaultLogConsoleFormat  string = "console" // Базовый формат вывода (console для локальной разработки)
	DefaultLogConsoleColored bool   = true
)

type LogConsoleConfig struct {
	Enabled bool   `mapstructure:"enabled" json:"enabled,omitempty" yaml:"enabled,omitempty" toml:"enabled,omitempty"`
	Level   string `mapstructure:"level" json:"level,omitempty" yaml:"level,omitempty" toml:"level,omitempty"`
	Format  string `mapstructure:"format" json:"format,omitempty" yaml:"format,omitempty" toml:"format,omitempty"`
	Colored bool   `mapstructure:"colored" json:"colored,omitempty" yaml:"colored,omitempty" toml:"colored,omitempty"`
}

func NewLogConsoleConfig(
	enabled bool,
	level string,
	format string,
	colored bool,
) *LogConsoleConfig {
	return &LogConsoleConfig{
		Enabled: enabled,
		Level:   level,
		Format:  format,
		Colored: colored,
	}
}

func DefaultLogConsoleConfig() *LogConsoleConfig {
	return NewLogConsoleConfig(
		DefaultLogConsoleEnabled,
		DefaultLogConsoleLevel,
		DefaultLogConsoleFormat,
		DefaultLogConsoleColored,
	)
}

func (lc *LogConsoleConfig) Validate() error {
	if !lc.Enabled {
		return nil
	}
	if strings.TrimSpace(lc.Level) == "" {
		return errs.NewConfigValidateError("log console", "level", "is required", nil)
	}
	if strings.TrimSpace(lc.Format) == "" {
		return errs.NewConfigValidateError("log console", "format", "is required", nil)
	}

	return nil
}

// DefaultLogConsoleSettingsBuilder console log settings wih defaults SettingsBuilder
func DefaultLogConsoleSettingsBuilder(keyPrefix, flagPrefix string) *SettingsBuilder {
	return NewSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeyLogConsoleEnabled, TemplateFlagLogConsoleEnabled, DefaultLogConsoleEnabled, "%s console logging").
		WithTemplated(TemplateKeyLogConsoleLevel, TemplateFlagLogConsoleLevel, DefaultLogConsoleLevel, "%s console log level").
		WithTemplated(TemplateKeyLogConsoleColored, TemplateFlagLogConsoleColored, DefaultLogConsoleColored, "%s console colored logging").
		WithTemplated(TemplateKeyLogConsoleFormat, TemplateFlagLogConsoleFormat, DefaultLogConsoleEnabled, "%s console log format")
}

// FullLogConsoleSettingsBuilder console log all settings SettingsBuilder
func FullLogConsoleSettingsBuilder(keyPrefix, flagPrefix string) *SettingsBuilder {
	return DefaultLogConsoleSettingsBuilder(keyPrefix, flagPrefix)
}
