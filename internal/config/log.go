package config

import (
	pkgconf "github.com/ElfAstAhe/go-service-template/pkg/config"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	pkgextconf "github.com/ElfAstAhe/go-service-template/pkg/ext/config"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

const (
	defaultLogFilePath string = "./example-service.log"
)

// LogConfig определяет конфигурацию подсистемы логирования сервиса,
// объединяя корневые настройки логгера с параметрами консольного и файлового приёмников.
type LogConfig struct {
	*pkgconf.LogConfig `mapstructure:",squash"`
	// Console содержит настройки вывода логов в стандартный поток (stdout/stderr).
	Console *pkgextconf.ZapConsoleLogConfig `mapstructure:"console" json:"console,omitempty" yaml:"console,omitempty" toml:"console,omitempty"`
	// File содержит настройки записи логов в файл с ротацией.
	File *pkgextconf.ZapFileLogConfig `mapstructure:"file" json:"file,omitempty" yaml:"file,omitempty" toml:"file,omitempty"`
}

var _ pkgconf.Validator = (*LogConfig)(nil)

// NewLogConfig создаёт экземпляр [LogConfig] с явно заданными параметрами.
func NewLogConfig(
	base *pkgconf.LogConfig,
	console *pkgextconf.ZapConsoleLogConfig,
	file *pkgextconf.ZapFileLogConfig,
) *LogConfig {
	return &LogConfig{
		LogConfig: base,
		Console:   console,
		File:      file,
	}
}

// NewDefaultLogConfig создаёт экземпляр [LogConfig], заполненный значениями по умолчанию.
func NewDefaultLogConfig() *LogConfig {
	fileCfg := pkgextconf.NewDefaultZapFileLogConfig()
	fileCfg.FilePath = defaultLogFilePath

	return NewLogConfig(
		pkgconf.NewDefaultLogConfig(),
		pkgextconf.NewDefaultZapConsoleLogConfig(),
		fileCfg,
	)
}

// Validate проверяет корректность корневых параметров логирования и всех сконфигурированных приёмников.
func (lc *LogConfig) Validate() error {
	if utils.IsNil(lc.LogConfig) {
		return errs.NewConfigValidateError("log", "base", "is required", nil)
	}
	if utils.IsNil(lc.Console) {
		return errs.NewConfigValidateError("log", "console", "is required", nil)
	}
	if utils.IsNil(lc.File) {
		return errs.NewConfigValidateError("log", "file", "is required", nil)
	}
	if err := lc.LogConfig.Validate(); err != nil {
		return errs.NewConfigValidateError("log", "base", "validation failed", err)
	}
	if err := lc.Console.Validate(); err != nil {
		return errs.NewConfigValidateError("log", "console", "validation failed", err)
	}
	if err := lc.File.Validate(); err != nil {
		return errs.NewConfigValidateError("log", "file", "validation failed", err)
	}
	if !lc.Console.Enabled && !lc.File.Enabled {
		return errs.NewConfigValidateError("log", "sinks", "at least one log sink (console or file) must be enabled", nil)
	}

	return nil
}

func logSettingsBuilder(keyPrefix, flagPrefix string) *pkgconf.SettingsBuilder {
	return pkgconf.FullLogSettingsBuilder(keyPrefix, flagPrefix).
		WithSubBuilder(pkgextconf.FullZapConsoleLogSettingsBuilder(keyPrefix+".console", flagPrefix)).
		WithSubBuilder(pkgextconf.DefaultZapFileLogSettingsBuilder(keyPrefix+".file", flagPrefix).
			WithTemplated(pkgextconf.TemplateKeyZapFileLogFilePath, pkgextconf.TemplateFlagZapFileLogFilePath, defaultLogFilePath, "%s log file path"))
}
