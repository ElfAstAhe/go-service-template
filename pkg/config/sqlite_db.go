package config

import (
	"slices"
	"strings"
	"time"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// Шаблоны CLI-флагов для расширенных параметров подключения и PRAGMA-настроек SQLite.
// В плейсхолдер %s подставляется префикс флагов (например, "db" или "sqlite").
const (
	// TemplateFlagSQLiteDBBusyTimeout задаёт шаблон CLI-флага времени ожидания снятия блокировки базы данных (SQLITE_BUSY).
	TemplateFlagSQLiteDBBusyTimeout string = "%s-busy-timeout"
	// TemplateFlagSQLiteDBJournalMode задаёт шаблон CLI-флага режима журналирования SQLite (WAL, DELETE, TRUNCATE, PERSIST, MEMORY, OFF).
	TemplateFlagSQLiteDBJournalMode string = "%s-journal-mode"
	// TemplateFlagSQLiteDBForeignKeys задаёт шаблон CLI-флага включения контроля ссылочной целостности (PRAGMA foreign_keys).
	TemplateFlagSQLiteDBForeignKeys string = "%s-foreign-keys"
)

// Шаблоны строковых ключей конфигурации (Viper/YAML/JSON/TOML/ENV) для расширенных параметров SQLite.
const (
	// TemplateKeySQLiteDBBusyTimeout задаёт шаблон ключа конфигурации таймаута ожидания блокировки SQLite.
	TemplateKeySQLiteDBBusyTimeout string = "%s.busy_timeout"
	// TemplateKeySQLiteDBJournalMode задаёт шаблон ключа конфигурации режима журналирования SQLite.
	TemplateKeySQLiteDBJournalMode string = "%s.journal_mode"
	// TemplateKeySQLiteDBForeignKeys задаёт шаблон ключа конфигурации проверки внешних ключей в SQLite.
	TemplateKeySQLiteDBForeignKeys string = "%s.foreign_keys"
)

// Значения по умолчанию для расширенных параметров подключения к SQLite (Prod-Ready конфигурация).
const (
	// DefaultSQLiteDBDriver задаёт имя SQL-драйвера SQLite по умолчанию.
	DefaultSQLiteDBDriver string = "sqlite3"
	// DefaultSQLiteDBBusyTimeout задаёт порог ожидания освобождения блокировки файла БД при конкурентной записи.
	DefaultSQLiteDBBusyTimeout time.Duration = 5 * time.Second
	// DefaultSQLiteDBJournalMode задаёт режим журналирования Write-Ahead Logging (WAL) для конкурентного чтения/записи.
	DefaultSQLiteDBJournalMode string = "WAL"
	// DefaultSQLiteDBForeignKeys включает принудительную проверку внешних ключей по умолчанию.
	DefaultSQLiteDBForeignKeys bool = true
)

// SQLiteDBConfig расширяет базовую конфигурацию пула соединений [DBConfig] специфичными
// для SQLite параметрами блокировок, журналирования и контроля ссылочной целостности.
type SQLiteDBConfig struct {
	*DBConfig `mapstructure:",squash"`
	// BusyTimeout задаёт максимальное время ожидания снятия блокировки файла БД (PRAGMA busy_timeout).
	BusyTimeout time.Duration `mapstructure:"busy_timeout" json:"busy_timeout,omitempty" yaml:"busy_timeout,omitempty" toml:"busy_timeout,omitempty"`
	// JournalMode задаёт режим ведения журнала транзакций SQLite (например, "WAL", "DELETE", "MEMORY").
	JournalMode string `mapstructure:"journal_mode" json:"journal_mode,omitempty" yaml:"journal_mode,omitempty" toml:"journal_mode,omitempty"`
	// ForeignKeys определяет, включена ли проверка ограничений внешних ключей (PRAGMA foreign_keys).
	ForeignKeys bool `mapstructure:"foreign_keys" json:"foreign_keys,omitempty" yaml:"foreign_keys,omitempty" toml:"foreign_keys,omitempty"`
}

// NewSQLiteDBConfig создает и инициализирует новый экземпляр [SQLiteDBConfig] на основе базовой
// конфигурации [DBConfig] и специфичных параметров SQLite.
func NewSQLiteDBConfig(
	conf *DBConfig,
	busyTimeout time.Duration,
	journalMode string,
	foreignKeys bool,
) *SQLiteDBConfig {
	return &SQLiteDBConfig{
		DBConfig:    conf,
		BusyTimeout: busyTimeout,
		JournalMode: journalMode,
		ForeignKeys: foreignKeys,
	}
}

// NewDefaultSQLiteDBConfig создает экземпляр [SQLiteDBConfig], наполненный системными значениями по умолчанию
// ([DefaultDBConfig] с драйвером [DefaultSQLiteDBDriver], [DefaultSQLiteDBBusyTimeout],
// [DefaultSQLiteDBJournalMode] и [DefaultSQLiteDBForeignKeys]).
func NewDefaultSQLiteDBConfig() *SQLiteDBConfig {
	base := DefaultDBConfig()
	base.Driver = DefaultSQLiteDBDriver

	return NewSQLiteDBConfig(
		base,
		DefaultSQLiteDBBusyTimeout,
		DefaultSQLiteDBJournalMode,
		DefaultSQLiteDBForeignKeys,
	)
}

// Validate осуществляет семантическую проверку базовых параметров пула соединений и настроек SQLite
// на этапе запуска микросервиса (Bootstrap Phase).
//
// Возвращает ошибку валидации конфигурации, если экземпляр или встроенный [DBConfig] равны nil,
// базовые параметры некорректны, [SQLiteDBConfig.BusyTimeout] < 0 или задан неподдерживаемый
// режим журналирования [SQLiteDBConfig.JournalMode].
func (sq *SQLiteDBConfig) Validate() error {
	if utils.IsNil(sq) {
		return errs.NewConfigValidateError("sqlite db", "", "config is nil", nil)
	}
	if utils.IsNil(sq.DBConfig) {
		return errs.NewConfigValidateError("sqlite db", "base", "base config is nil", nil)
	}
	if err := sq.DBConfig.Validate(); err != nil {
		return errs.NewConfigValidateError("sqlite db", "base", "validation failed", err)
	}
	if sq.BusyTimeout < 0 {
		return errs.NewConfigValidateError("sqlite db", "busy_timeout", "must be greater than or equal to 0", nil)
	}

	mode := strings.ToUpper(strings.TrimSpace(sq.JournalMode))
	allowedModes := []string{"DELETE", "TRUNCATE", "PERSIST", "MEMORY", "WAL", "OFF"}
	if !slices.Contains(allowedModes, mode) {
		return errs.NewConfigValidateError("sqlite db", "journal_mode", "must be one of DELETE, TRUNCATE, PERSIST, MEMORY, WAL, OFF", nil)
	}

	return nil
}

// DefaultSQLiteDBSettingsBuilder расширяет [DefaultDBSettingsBuilder] опциональными параметрами SQLite
// ([TemplateKeySQLiteDBBusyTimeout], [TemplateKeySQLiteDBJournalMode], [TemplateKeySQLiteDBForeignKeys])
// со значениями по умолчанию.
func DefaultSQLiteDBSettingsBuilder(keyPrefix, flagPrefix string) *SettingsBuilder {
	return DefaultDBSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeySQLiteDBBusyTimeout, TemplateFlagSQLiteDBBusyTimeout, DefaultSQLiteDBBusyTimeout, "%s SQLite busy timeout").
		WithTemplated(TemplateKeySQLiteDBJournalMode, TemplateFlagSQLiteDBJournalMode, DefaultSQLiteDBJournalMode, "%s SQLite journal mode (WAL, DELETE, MEMORY, etc.)").
		WithTemplated(TemplateKeySQLiteDBForeignKeys, TemplateFlagSQLiteDBForeignKeys, DefaultSQLiteDBForeignKeys, "%s SQLite enable foreign keys")
}

// FullSQLiteDBSettingsBuilder расширяет [DefaultSQLiteDBSettingsBuilder] обязательным параметром
// строки подключения (DSN) для полной регистрации CLI-флагов и ключей конфигурации SQLite.
func FullSQLiteDBSettingsBuilder(keyPrefix, flagPrefix string) *SettingsBuilder {
	return DefaultSQLiteDBSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeyDBDSN, TemplateFlagDBDSN, "", "%s SQLite DSN")
}
