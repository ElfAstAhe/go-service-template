package config

import (
	"strings"

	"github.com/ElfAstAhe/go-service-template/pkg/config"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
)

// Шаблоны CLI-флагов для настройки файлового стока zap.
const (
	TemplateFlagZapFileLogEnabled          string = "%s-log"
	TemplateFlagZapFileLogLevel            string = "%s-level"
	TemplateFlagZapFileLogEncoder          string = "%s-encoder"
	TemplateFlagZapFileLogTimeEncoder      string = "%s-time-encoder"
	TemplateFlagZapFileLogFilePath         string = "%s-file-path"
	TemplateFlagZapFileLogMaxSizeMb        string = "%s-max-size-mb"
	TemplateFlagZapFileLogMaxAgeDays       string = "%s-max-age-days"
	TemplateFlagZapFileLogMaxBackups       string = "%s-max-backups"
	TemplateFlagZapFileLogBackupsLocalTime string = "%s-backups-local-time"
	TemplateFlagZapFileLogCompress         string = "%s-compress"
)

// Шаблоны ключей конфигурации для настройки файлового стока zap.
const (
	TemplateKeyZapFileLogEnabled          string = "%s.enabled"
	TemplateKeyZapFileLogLevel            string = "%s.level"
	TemplateKeyZapFileLogEncoder          string = "%s.encoder"
	TemplateKeyZapFileLogTimeEncoder      string = "%s.time_encoder"
	TemplateKeyZapFileLogFilePath         string = "%s.file_path"
	TemplateKeyZapFileLogMaxSizeMb        string = "%s.max_size_mb"
	TemplateKeyZapFileLogMaxAgeDays       string = "%s.max_age_days"
	TemplateKeyZapFileLogMaxBackups       string = "%s.max_backups"
	TemplateKeyZapFileLogBackupsLocalTime string = "%s.backups_local_time"
	TemplateKeyZapFileLogCompress         string = "%s.compress"
)

// Значения по умолчанию для файлового стока zap.
const (
	DefaultZapFileLogEnabled          bool   = true
	DefaultZapFileLogLevel            string = "info"
	DefaultZapFileLogEncoder          string = "default"
	DefaultZapFileLogTimeEncoder      string = "DEFAULT"
	DefaultZapFileLogFilePath         string = "./log/service.log"
	DefaultZapFileLogMaxSizeMb        int    = 10
	DefaultZapFileLogMaxAgeDays       int    = 7
	DefaultZapFileLogMaxBackups       int    = 10
	DefaultZapFileLogBackupsLocalTime bool   = true
	DefaultZapFileLogCompress         bool   = true
)

// ZapFileLogConfig определяет конфигурацию файлового приёмника логов с поддержкой ротации для zap.
type ZapFileLogConfig struct {
	// Enabled включает или отключает запись логов в файл.
	Enabled bool `mapstructure:"enabled" json:"enabled,omitempty" yaml:"enabled,omitempty" toml:"enabled,omitempty"`
	// Level задаёт минимальный порог важности сообщений, записываемых в данный файл.
	Level string `mapstructure:"level" json:"level,omitempty" yaml:"level,omitempty" toml:"level,omitempty"`
	// Encoder определяет формат представления записей в файле (FormatConsole или FormatJSON).
	Encoder string `mapstructure:"encoder" json:"encoder,omitempty" yaml:"encoder,omitempty" toml:"encoder,omitempty"`
	// TimeEncoder задаёт способ форматирования даты и времени в записях.
	TimeEncoder string `mapstructure:"time_encoder" json:"time_encoder,omitempty" yaml:"time_encoder,omitempty" toml:"time_encoder,omitempty"`
	// FilePath задаёт полный или относительный путь к активному файлу логов.
	FilePath string `mapstructure:"file_path" json:"file_path,omitempty" yaml:"file_path,omitempty" toml:"file_path,omitempty"`
	// MaxSizeMb задаёт предельный размер файла в мегабайтах, при достижении которого выполняется ротация.
	MaxSizeMb int `mapstructure:"max_size_mb" json:"max_size_mb,omitempty" yaml:"max_size_mb,omitempty" toml:"max_size_mb,omitempty"`
	// MaxAgeDays задаёт срок хранения архивных файлов в днях до их автоматического удаления.
	MaxAgeDays int `mapstructure:"max_age_days" json:"max_age_days,omitempty" yaml:"max_age_days,omitempty" toml:"max_age_days,omitempty"`
	// MaxBackups ограничивает количество одновременно хранимых ротированных файлов (0 — без ограничения по количеству).
	MaxBackups int `mapstructure:"max_backups" json:"max_backups,omitempty" yaml:"max_backups,omitempty" toml:"max_backups,omitempty"`
	// BackupsLocalTime указывает, использовать ли локальное время сервера вместо UTC при формировании временной метки в имени архива.
	BackupsLocalTime bool `mapstructure:"backups_local_time" json:"backups_local_time,omitempty" yaml:"backups_local_time,omitempty" toml:"backups_local_time,omitempty"`
	// Compress включает автоматическое gzip-сжатие ротированных файлов логов.
	Compress bool `mapstructure:"compress" json:"compress,omitempty" yaml:"compress,omitempty" toml:"compress,omitempty"`
}

// NewZapFileLogConfig создаёт экземпляр [ZapFileLogConfig] с явно заданными параметрами.
func NewZapFileLogConfig(
	enabled bool,
	level string,
	encoder string,
	timeEncoder string,
	filePath string,
	maxSizeMb int,
	maxAgeDays int,
	maxBackups int,
	backupLocalTime bool,
	compress bool,
) *ZapFileLogConfig {
	return &ZapFileLogConfig{
		Enabled:          enabled,
		Level:            level,
		Encoder:          encoder,
		TimeEncoder:      timeEncoder,
		FilePath:         filePath,
		MaxSizeMb:        maxSizeMb,
		MaxAgeDays:       maxAgeDays,
		MaxBackups:       maxBackups,
		BackupsLocalTime: backupLocalTime,
		Compress:         compress,
	}
}

// NewDefaultZapFileLogConfig создаёт экземпляр [ZapFileLogConfig], заполненный значениями по умолчанию.
func NewDefaultZapFileLogConfig() *ZapFileLogConfig {
	return NewZapFileLogConfig(
		DefaultZapFileLogEnabled,
		DefaultZapFileLogLevel,
		DefaultZapFileLogEncoder,
		DefaultZapFileLogTimeEncoder,
		DefaultZapFileLogFilePath,
		DefaultZapFileLogMaxSizeMb,
		DefaultZapFileLogMaxAgeDays,
		DefaultZapFileLogMaxBackups,
		DefaultZapFileLogBackupsLocalTime,
		DefaultZapFileLogCompress,
	)
}

// Validate проверяет корректность параметров файлового приёмника логов, если он включён.
func (zfl *ZapFileLogConfig) Validate() error {
	if !zfl.Enabled {
		return nil
	}
	if strings.TrimSpace(zfl.Level) == "" {
		return errs.NewConfigValidateError("zap file log", "level", "is required", nil)
	}
	if strings.TrimSpace(zfl.Encoder) == "" {
		return errs.NewConfigValidateError("zap file log", "encoder", "is required", nil)
	}
	if strings.TrimSpace(zfl.TimeEncoder) == "" {
		return errs.NewConfigValidateError("zap file log", "time_encoder", "is required", nil)
	}
	if strings.TrimSpace(zfl.FilePath) == "" {
		return errs.NewConfigValidateError("zap file log", "file_path", "is required", nil)
	}
	if zfl.MaxSizeMb <= 0 {
		return errs.NewConfigValidateError("zap file log", "max_size_mb", "must be greater than 0", nil)
	}
	if zfl.MaxAgeDays < 0 {
		return errs.NewConfigValidateError("zap file log", "max_age_days", "must be greater or equal than 0", nil)
	}
	if zfl.MaxBackups < 0 {
		return errs.NewConfigValidateError("zap file log", "max_backups", "must be greater or equal than 0", nil)
	}

	return nil
}

// DefaultZapFileLogSettingsBuilder регистрирует базовый набор ключей и CLI-флагов
// для конфигурации файлового стока zap с заданными префиксами.
func DefaultZapFileLogSettingsBuilder(keyPrefix, flagPrefix string) *config.SettingsBuilder {
	return config.NewSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeyZapFileLogEnabled, TemplateFlagZapFileLogEnabled, DefaultZapFileLogEnabled, "%s log enabled").
		WithTemplated(TemplateKeyZapFileLogLevel, TemplateFlagZapFileLogLevel, DefaultZapFileLogLevel, "%s log level").
		WithTemplated(TemplateKeyZapFileLogEncoder, TemplateFlagZapFileLogEncoder, DefaultZapFileLogEncoder, "%s log encoder").
		WithTemplated(TemplateKeyZapFileLogTimeEncoder, TemplateFlagZapFileLogTimeEncoder, DefaultZapFileLogTimeEncoder, "%s log time encoder").
		WithTemplated(TemplateKeyZapFileLogFilePath, TemplateFlagZapFileLogFilePath, DefaultZapFileLogFilePath, "%s log file path").
		WithTemplated(TemplateKeyZapFileLogMaxSizeMb, TemplateFlagZapFileLogMaxSizeMb, DefaultZapFileLogMaxSizeMb, "%s log max size MB").
		WithTemplated(TemplateKeyZapFileLogMaxAgeDays, TemplateFlagZapFileLogMaxAgeDays, DefaultZapFileLogMaxAgeDays, "%s log max age days").
		WithTemplated(TemplateKeyZapFileLogMaxBackups, TemplateFlagZapFileLogMaxBackups, DefaultZapFileLogMaxBackups, "%s log max backups").
		WithTemplated(TemplateKeyZapFileLogBackupsLocalTime, TemplateFlagZapFileLogBackupsLocalTime, DefaultZapFileLogBackupsLocalTime, "%s log backups local time").
		WithTemplated(TemplateKeyZapFileLogCompress, TemplateFlagZapFileLogCompress, DefaultZapFileLogCompress, "%s compress log")
}

// FullZapFileLogSettingsBuilder регистрирует полный набор ключей и CLI-флагов
// для конфигурации файлового стока zap с заданными префиксами.
func FullZapFileLogSettingsBuilder(keyPrefix, flagPrefix string) *config.SettingsBuilder {
	return DefaultZapFileLogSettingsBuilder(keyPrefix, flagPrefix)
}
