package config

import (
	"time"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
)

// CLI-флаги низкоуровневых параметров подключения и тюнинга пула реляционной СУБД.
const (
	TemplateFlagPgDBDriver              string = "%s-driver"            // CLI-флаг типа SQL-драйвера (postgres, mysql, etc.)
	TemplateFlagPgDBDSN                 string = "%s-dsn"               // CLI-флаг строки подключения Data Source Name
	TemplateFlagPgDBMaxOpenConns        string = "%s-max-open-conns"    // CLI-флаг жесткого верхнего лимита открытых соединений СУБД
	TemplateFlagPgDBMaxIdleConns        string = "%s-max-idle-conns"    // CLI-флаг жесткого лимита удерживаемых idle-сокетов пула
	TemplateFlagPgDBConnMaxIdleLifetime string = "%s-max-idle-lifetime" // CLI-флаг лимита времени жизни idle-сессий СУБД
	TemplateFlagPgDBConnMaxLifetime     string = "%s-max-lifetime"
	TemplateFlagPgDBConnTimeout         string = "%s-conn-timeout" // CLI-флаг таймаута установки первичной сетевой сессии
)

// ====================================================================
// DB
// ====================================================================
// Строковые ключи Viper-маппинга для иерархического связывания параметров реляционной СУБД.
const (
	TemplateKeyPgDBDriver              string = "%s.driver"
	TemplateKeyPgDBDSN                 string = "%s.dsn"
	TemplateKeyPgDBMaxOpenConns        string = "%s.max_open_conns"
	TemplateKeyPgDBMaxIdleConns        string = "%s.max_idle_conns"
	TemplateKeyPgDBConnMaxIdleLifetime string = "%s.conn_max_idle_lifetime"
	TemplateKeyPgDBConnMaxLifetime     string = "%s.conn_max_lifetime"
	TemplateKeyPgDBConnTimeout         string = "%s.conn_timeout"
)

// ====================================================================
// DB defaults (only pool settings)
// ====================================================================
// Конфигурация по умолчанию для пула соединений реляционной базы данных (Prod-Ready конфигурация).
const (
	DefaultPgDBDriver              string        = "postgres"       // Инициализируется пустым, требуя явного переопределения (postgres/mysql)
	DefaultPgDBMaxOpenConns        int           = 32               // Верхний лимит одновременно открытых сетевых сокетов к СУБД
	DefaultPgDBMaxIdleConns        int           = 4                // Жесткий лимит удерживаемых простаивающих сокетов в пуле
	DefaultPgDBConnMaxIdleLifetime time.Duration = 60 * time.Second // Лимит жизненного цикла idle-сессий для защиты от закрытия балансировщиком
	DefaultPgDBConnMaxLifetime     time.Duration = 5 * time.Minute
	DefaultPgDBConnTimeout         time.Duration = 30 * time.Second // Порог ожидания при первичной установке TCP-сессии с базой
)

// PgDBConfig — настройки основной реляционной базы данных
//
// Инкапсулирует конфигурационные параметры пула соединений, строковые dsn-секреты
// и сетевые лимиты для основной реляционной СУБД (PostgreSQL, MySQL).
type PgDBConfig struct {
	Driver              string        `mapstructure:"driver" json:"driver,omitempty" yaml:"driver,omitempty" toml:"driver,omitempty"`
	DSN                 string        `mapstructure:"dsn" json:"dsn,omitempty" yaml:"dsn,omitempty" toml:"dsn,omitempty"`
	MaxOpenConns        int           `mapstructure:"max_open_conns" json:"max_open_conns,omitempty" yaml:"max_open_conns,omitempty" toml:"max_open_conns,omitempty"`
	MaxIdleConns        int           `mapstructure:"max_idle_conns" json:"max_idle_conns,omitempty" yaml:"max_idle_conns,omitempty" toml:"max_idle_conns,omitempty"`
	ConnMaxIdleLifetime time.Duration `mapstructure:"conn_max_idle_lifetime" json:"conn_max_idle_lifetime,omitempty" yaml:"conn_max_idle_lifetime,omitempty" toml:"conn_max_idle_lifetime,omitempty"`
	ConnMaxLifetime     time.Duration `mapstructure:"conn_max_lifetime" json:"conn_max_lifetime,omitempty" yaml:"conn_max_lifetime,omitempty" toml:"conn_max_lifetime,omitempty"`
	ConnTimeout         time.Duration `mapstructure:"conn_timeout" json:"conn_timeout,omitempty" yaml:"conn_timeout,omitempty" toml:"conn_timeout,omitempty"`
}

// NewPgDBConfig — фабричный конструктор конфигурации репозиториев СУБД.
// Внимание: аргумент сonnTimeout на строке 33 содержит кириллический символ 'с'.
func NewPgDBConfig(
	driver,
	dsn string,
	maxOpenConns,
	maxIdleConns int,
	connMaxIdleLifetime,
	connMaxLifetime,
	сonnTimeout time.Duration,
) *PgDBConfig {
	return &PgDBConfig{
		Driver:              driver,
		DSN:                 dsn,
		MaxOpenConns:        maxOpenConns,
		MaxIdleConns:        maxIdleConns,
		ConnMaxIdleLifetime: connMaxIdleLifetime,
		ConnMaxLifetime:     connMaxLifetime,
		ConnTimeout:         сonnTimeout,
	}
}

// NewDefaultPgDBConfig собирает базовую конфигурацию СУБД, наполняя её системными константными дефолтами фреймворка.
func NewDefaultPgDBConfig() *PgDBConfig {
	return NewPgDBConfig(
		DefaultPgDBDriver,
		"",
		DefaultPgDBMaxOpenConns,
		DefaultPgDBMaxIdleConns,
		DefaultPgDBConnMaxIdleLifetime,
		DefaultPgDBConnMaxLifetime,
		DefaultPgDBConnTimeout,
	)
}

// Validate осуществляет семантическую проверку параметров пула соединений на этапе запуска микросервиса (Bootstrap Phase).
// Полностью пресекает попытки запуска приложения с пустыми строками подключений или невалидными таймаутами.
func (pg *PgDBConfig) Validate() error {
	if pg.Driver == "" {
		return errs.NewConfigValidateError("pg db", "driver", "must not be empty", nil)
	}
	if pg.DSN == "" {
		return errs.NewConfigValidateError("pg db", "dsn", "must not be empty", nil)
	}
	if pg.MaxOpenConns <= 0 {
		return errs.NewConfigValidateError("pg db", "max_open_conns", "must be more than 0", nil)
	}
	if pg.MaxIdleConns <= 0 {
		return errs.NewConfigValidateError("pg db", "max_idle_conns", "must be more than 0", nil)
	}
	if pg.ConnMaxIdleLifetime <= 0 {
		return errs.NewConfigValidateError("pg db", "conn_max_idle_lifetime", "must be more than 0", nil)
	}
	if pg.ConnTimeout <= 0 {
		return errs.NewConfigValidateError("pg db", "conn_timeout", "must be more than 0", nil)
	}

	return nil
}

// DefaultPgDBSettingsBuilder db settings with defaults SettingsBuilder
func DefaultPgDBSettingsBuilder(keyPrefix, flagPrefix string) *SettingsBuilder {
	return NewSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeyPgDBDriver, TemplateFlagPgDBDriver, DefaultPgDBDriver, "%s DB driver name (pgx, postgres, mysql, etc.").
		WithTemplated(TemplateKeyPgDBMaxOpenConns, TemplateFlagPgDBMaxOpenConns, DefaultPgDBMaxOpenConns, "%s DB max open connections").
		WithTemplated(TemplateKeyPgDBMaxIdleConns, TemplateFlagPgDBMaxIdleConns, DefaultPgDBMaxIdleConns, "%s DB max idle connections").
		WithTemplated(TemplateKeyPgDBConnMaxIdleLifetime, TemplateFlagPgDBConnMaxIdleLifetime, DefaultPgDBConnMaxIdleLifetime, "%s DB max idle connection lifetime").
		WithTemplated(TemplateKeyPgDBConnMaxLifetime, TemplateFlagPgDBConnMaxLifetime, DefaultPgDBConnMaxLifetime, "%s DB max connection lifetime").
		WithTemplated(TemplateKeyPgDBConnTimeout, TemplateFlagPgDBConnTimeout, DefaultPgDBConnTimeout, "%s DB connection timeout")
}

// FullPgDBSettingsBuilder db all settings SettingsBuilder
func FullPgDBSettingsBuilder(keyPrefix, flagPrefix string) *SettingsBuilder {
	return DefaultPgDBSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeyPgDBDSN, TemplateFlagPgDBDSN, "", "%s DB DSN")
}
