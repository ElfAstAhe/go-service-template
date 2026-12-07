package db

import (
	"slices"
	"strings"
	"time"

	"github.com/ElfAstAhe/go-service-template/pkg/config"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// Шаблоны CLI-флагов для расширенных параметров подключения и PRAGMA-настроек SQLite.
// В плейсхолдер %s подставляется префикс флагов (например, "db" или "sqlite").
const (
	// TemplateFlagSQLiteBusyTimeout задаёт шаблон CLI-флага времени ожидания снятия блокировки базы данных (SQLITE_BUSY).
	TemplateFlagSQLiteBusyTimeout string = "%s-busy-timeout"
	// TemplateFlagSQLiteJournalMode задаёт шаблон CLI-флага режима журналирования SQLite (WAL, DELETE, TRUNCATE, PERSIST, MEMORY, OFF).
	TemplateFlagSQLiteJournalMode string = "%s-journal-mode"
	// TemplateFlagSQLiteForeignKeys задаёт шаблон CLI-флага включения контроля ссылочной целостности (PRAGMA foreign_keys).
	TemplateFlagSQLiteForeignKeys string = "%s-foreign-keys"
)

// Шаблоны строковых ключей конфигурации (Viper/YAML/JSON/TOML/ENV) для расширенных параметров SQLite.
const (
	// TemplateKeySQLiteBusyTimeout задаёт шаблон ключа конфигурации таймаута ожидания блокировки SQLite.
	TemplateKeySQLiteBusyTimeout string = "%s.busy_timeout"
	// TemplateKeySQLiteJournalMode задаёт шаблон ключа конфигурации режима журналирования SQLite.
	TemplateKeySQLiteJournalMode string = "%s.journal_mode"
	// TemplateKeySQLiteForeignKeys задаёт шаблон ключа конфигурации проверки внешних ключей в SQLite.
	TemplateKeySQLiteForeignKeys string = "%s.foreign_keys"
)

// Значения по умолчанию для расширенных параметров подключения к SQLite (Prod-Ready конфигурация).
const (
	// DefaultSQLiteDriver задаёт имя SQL-драйвера SQLite по умолчанию.
	DefaultSQLiteDriver string = "sqlite3"
	// DefaultSQLiteBusyTimeout задаёт порог ожидания освобождения блокировки файла БД при конкурентной записи.
	DefaultSQLiteBusyTimeout time.Duration = 5 * time.Second
	// DefaultSQLiteJournalMode задаёт режим журналирования Write-Ahead Logging (WAL) для конкурентного чтения/записи.
	DefaultSQLiteJournalMode string = "WAL"
	// DefaultSQLiteForeignKeys включает принудительную проверку внешних ключей по умолчанию.
	DefaultSQLiteForeignKeys bool = true
)

// SQLiteConfig расширяет базовую конфигурацию пула соединений [Config] специфичными
// для SQLite параметрами блокировок, журналирования и контроля ссылочной целостности.
type SQLiteConfig struct {
	*Config `mapstructure:",squash"`
	// BusyTimeout задаёт максимальное время ожидания снятия блокировки файла БД (PRAGMA busy_timeout).
	BusyTimeout time.Duration `mapstructure:"busy_timeout" json:"busy_timeout,omitempty" yaml:"busy_timeout,omitempty" toml:"busy_timeout,omitempty"`
	// JournalMode задаёт режим ведения журнала транзакций SQLite (например, "WAL", "DELETE", "MEMORY").
	JournalMode string `mapstructure:"journal_mode" json:"journal_mode,omitempty" yaml:"journal_mode,omitempty" toml:"journal_mode,omitempty"`
	// ForeignKeys определяет, включена ли проверка ограничений внешних ключей (PRAGMA foreign_keys).
	ForeignKeys bool `mapstructure:"foreign_keys" json:"foreign_keys,omitempty" yaml:"foreign_keys,omitempty" toml:"foreign_keys,omitempty"`
}

// NewSQLiteConfig создает и инициализирует новый экземпляр [SQLiteConfig] на основе базовой
// конфигурации [Config] и специфичных параметров SQLite.
func NewSQLiteConfig(
	conf *Config,
	busyTimeout time.Duration,
	journalMode string,
	foreignKeys bool,
) *SQLiteConfig {
	return &SQLiteConfig{
		Config:      conf,
		BusyTimeout: busyTimeout,
		JournalMode: journalMode,
		ForeignKeys: foreignKeys,
	}
}

// NewDefaultSQLiteConfig создает экземпляр [SQLiteConfig], наполненный системными значениями по умолчанию
// ([DefaultConfig] с драйвером [DefaultSQLiteDBDriver], [DefaultSQLiteDBBusyTimeout],
// [DefaultSQLiteDBJournalMode] и [DefaultSQLiteDBForeignKeys]).
func NewDefaultSQLiteConfig() *SQLiteConfig {
	base := DefaultConfig()
	base.Driver = DefaultSQLiteDriver

	return NewSQLiteConfig(
		base,
		DefaultSQLiteBusyTimeout,
		DefaultSQLiteJournalMode,
		DefaultSQLiteForeignKeys,
	)
}

// Validate осуществляет семантическую проверку базовых параметров пула соединений и настроек SQLite
// на этапе запуска микросервиса (Bootstrap Phase).
//
// Возвращает ошибку валидации конфигурации, если экземпляр или встроенный [Config] равны nil,
// базовые параметры некорректны, [SQLiteConfig.BusyTimeout] < 0 или задан неподдерживаемый
// режим журналирования [SQLiteConfig.JournalMode].
func (sq *SQLiteConfig) Validate() error {
	if utils.IsNil(sq) {
		return errs.NewConfigValidateError("sqlite db", "", "config is nil", nil)
	}
	if utils.IsNil(sq.Config) {
		return errs.NewConfigValidateError("sqlite db", "base", "base config is nil", nil)
	}
	if err := sq.Config.Validate(); err != nil {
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

// DefaultSQLiteSettingsBuilder расширяет [DefaultConfigSettingsBuilder] опциональными параметрами SQLite
// ([TemplateKeySQLiteDBBusyTimeout], [TemplateKeySQLiteDBJournalMode], [TemplateKeySQLiteDBForeignKeys])
// со значениями по умолчанию.
func DefaultSQLiteSettingsBuilder(keyPrefix, flagPrefix string) *config.SettingsBuilder {
	return DefaultConfigSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeySQLiteBusyTimeout, TemplateFlagSQLiteBusyTimeout, DefaultSQLiteBusyTimeout, "%s SQLite busy timeout").
		WithTemplated(TemplateKeySQLiteJournalMode, TemplateFlagSQLiteJournalMode, DefaultSQLiteJournalMode, "%s SQLite journal mode (WAL, DELETE, MEMORY, etc.)").
		WithTemplated(TemplateKeySQLiteForeignKeys, TemplateFlagSQLiteForeignKeys, DefaultSQLiteForeignKeys, "%s SQLite enable foreign keys")
}

// FullSQLiteSettingsBuilder расширяет [DefaultSQLiteSettingsBuilder] обязательным параметром
// строки подключения (DSN) для полной регистрации CLI-флагов и ключей конфигурации SQLite.
func FullSQLiteSettingsBuilder(keyPrefix, flagPrefix string) *config.SettingsBuilder {
	return DefaultSQLiteSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeyDSN, TemplateFlagDSN, "", "%s SQLite DSN")
}
