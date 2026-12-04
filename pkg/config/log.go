package config

import (
	"strings"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
)

// Шаблоны CLI-флагов для настройки корневых параметров подсистемы логирования.
const (
	TemplateFlagLogStackTraceLevel string = "%s-stack-trace-level"
	TemplateFlagLogCaller          string = "%s-caller"
)

// Шаблоны ключей конфигурации для иерархического связывания корневых параметров логирования.
const (
	TemplateKeyLogStackTraceLevel string = "%s.stack_trace_level"
	TemplateKeyLogCaller          string = "%s.caller"
)

// Значения по умолчанию для корневых параметров подсистемы логирования.
const (
	DefaultLogStackTraceLevel string = "error"
	DefaultLogCaller          bool   = true
)

// LogConfig определяет корневые параметры подсистемы логирования, общие для всех приёмников.
type LogConfig struct {
	// StackTraceLevel задаёт минимальный уровень важности сообщений, начиная с которого захватывается стектрейс (debug, info, warn, error).
	StackTraceLevel string `mapstructure:"stack_trace_level" json:"stack_trace_level,omitempty" yaml:"stack_trace_level,omitempty" toml:"stack_trace_level,omitempty"`
	// Caller включает или отключает фиксацию имени файла и номера строки места вызова лога.
	Caller bool `mapstructure:"caller" json:"caller,omitempty" yaml:"caller,omitempty" toml:"caller,omitempty"`
}

// NewLogConfig создаёт экземпляр [LogConfig] с явно заданными параметрами.
func NewLogConfig(
	stackTraceLevel string,
	caller bool,
) *LogConfig {
	return &LogConfig{
		StackTraceLevel: stackTraceLevel,
		Caller:          caller,
	}
}

// NewDefaultLogConfig создаёт экземпляр [LogConfig], заполненный значениями по умолчанию.
func NewDefaultLogConfig() *LogConfig {
	return NewLogConfig(
		DefaultLogStackTraceLevel,
		DefaultLogCaller,
	)
}

// Validate проверяет корректность корневых параметров конфигурации логирования.
func (lc *LogConfig) Validate() error {
	if strings.TrimSpace(lc.StackTraceLevel) == "" {
		return errs.NewConfigValidateError("log", "stack_trace_level", "is required", nil)
	}

	return nil
}

// DefaultLogSettingsBuilder регистрирует базовый набор ключей и CLI-флагов
// для корневой конфигурации логирования с заданными префиксами.
func DefaultLogSettingsBuilder(keyPrefix, flagPrefix string) *SettingsBuilder {
	return NewSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeyLogStackTraceLevel, TemplateFlagLogStackTraceLevel, DefaultLogStackTraceLevel, "%s log stack trace level").
		WithTemplated(TemplateKeyLogCaller, TemplateFlagLogCaller, DefaultLogCaller, "%s log caller")
}

// FullLogSettingsBuilder регистрирует полный набор ключей и CLI-флагов
// для корневой конфигурации логирования с заданными префиксами.
func FullLogSettingsBuilder(keyPrefix, flagPrefix string) *SettingsBuilder {
	return DefaultLogSettingsBuilder(keyPrefix, flagPrefix)
}
