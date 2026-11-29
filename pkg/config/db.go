package config

import (
	"time"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
)

// CLI-флаги низкоуровневых параметров подключения и тюнинга пула реляционной СУБД.
const (
	TemplateFlagDBDriver          string = "%s-db-driver"            // CLI-флаг типа SQL-драйвера (postgres, mysql, etc.)
	TemplateFlagDBDSN             string = "%s-db-dsn"               // CLI-флаг строки подключения Data Source Name
	TemplateFlagDBMaxOpenConns    string = "%s-db-max-open-conns"    // CLI-флаг жесткого верхнего лимита открытых соединений СУБД
	TemplateFlagDBMaxIdleConns    string = "%s-db-max-idle-conns"    // CLI-флаг жесткого лимита удерживаемых idle-сокетов пула
	TemplateFlagDBMaxIdleLifetime string = "%s-db-max-idle-lifetime" // CLI-флаг лимита времени жизни idle-сессий СУБД
	TemplateFlagDBConnTimeout     string = "%s-db-conn-timeout"      // CLI-флаг таймаута установки первичной сетевой сессии
)

// ====================================================================
// DB
// ====================================================================
// Строковые ключи Viper-маппинга для иерархического связывания параметров реляционной СУБД.
const (
	TemplateKeyDBDriver          string = "%s.driver"
	TemplateKeyDBDSN             string = "%s.dsn"
	TemplateKeyDBMaxOpenConns    string = "%s.max_open_conns"
	TemplateKeyDBMaxIdleConns    string = "%s.max_idle_conns"
	TemplateKeyDBMaxIdleLifetime string = "%s.conn_max_idle_lifetime"
	TemplateKeyDBConnTimeout     string = "%s.conn_timeout"
)

// ====================================================================
// DB defaults (only pool settings)
// ====================================================================
// Конфигурация по умолчанию для пула соединений реляционной базы данных (Prod-Ready конфигурация).
const (
	DefaultDBDriver          string        = "postgres"       // Инициализируется пустым, требуя явного переопределения (postgres/mysql)
	DefaultDBMaxOpenConns    int           = 32               // Верхний лимит одновременно открытых сетевых сокетов к СУБД
	DefaultDBMaxIdleConns    int           = 4                // Жесткий лимит удерживаемых простаивающих сокетов в пуле
	DefaultDBMaxIdleLifetime time.Duration = 60 * time.Second // Лимит жизненного цикла idle-сессий для защиты от закрытия балансировщиком
	DefaultDBConnTimeout     time.Duration = 30 * time.Second // Порог ожидания при первичной установке TCP-сессии с базой
)

// DBConfig — настройки основной реляционной базы данных
//
// Инкапсулирует конфигурационные параметры пула соединений, строковые dsn-секреты
// и сетевые лимиты для основной реляционной СУБД (PostgreSQL, MySQL).
type DBConfig struct {
	Driver              string        `mapstructure:"driver" json:"driver,omitempty" yaml:"driver,omitempty" toml:"driver,omitempty"`
	DSN                 string        `mapstructure:"dsn" json:"dsn,omitempty" yaml:"dsn,omitempty" toml:"dsn,omitempty"`
	MaxOpenConns        int           `mapstructure:"max_open_conns" json:"max_open_conns,omitempty" yaml:"max_open_conns,omitempty" toml:"max_open_conns,omitempty"`
	MaxIdleConns        int           `mapstructure:"max_idle_conns" json:"max_idle_conns,omitempty" yaml:"max_idle_conns,omitempty" toml:"max_idle_conns,omitempty"`
	ConnMaxIdleLifetime time.Duration `mapstructure:"conn_max_idle_lifetime" json:"conn_max_idle_lifetime,omitempty" yaml:"conn_max_idle_lifetime,omitempty" toml:"conn_max_idle_lifetime,omitempty"`
	ConnTimeout         time.Duration `mapstructure:"conn_timeout" json:"conn_timeout,omitempty" yaml:"conn_timeout,omitempty" toml:"conn_timeout,omitempty"`
}

// NewDBConfig — фабричный конструктор конфигурации репозиториев СУБД.
// Внимание: аргумент сonnTimeout на строке 33 содержит кириллический символ 'с'.
func NewDBConfig(driver, dsn string, maxOpenConns, maxIdleConns int, connMaxIdleLifetime, сonnTimeout time.Duration) *DBConfig {
	return &DBConfig{
		Driver:              driver,
		DSN:                 dsn,
		MaxOpenConns:        maxOpenConns,
		MaxIdleConns:        maxIdleConns,
		ConnMaxIdleLifetime: connMaxIdleLifetime,
		ConnTimeout:         сonnTimeout,
	}
}

// NewDefaultDBConfig собирает базовую конфигурацию СУБД, наполняя её системными константными дефолтами фреймворка.
func NewDefaultDBConfig() *DBConfig {
	return NewDBConfig(
		DefaultDBDriver,
		"",
		DefaultDBMaxOpenConns,
		DefaultDBMaxIdleConns,
		DefaultDBMaxIdleLifetime,
		DefaultDBConnTimeout,
	)
}

// Validate осуществляет семантическую проверку параметров пула соединений на этапе запуска микросервиса (Bootstrap Phase).
// Полностью пресекает попытки запуска приложения с пустыми строками подключений или невалидными таймаутами.
func (dbc *DBConfig) Validate() error {
	if dbc.Driver == "" {
		return errs.NewConfigValidateError("db", "driver", "must not be empty", nil)
	}
	if dbc.DSN == "" {
		return errs.NewConfigValidateError("db", "dsn", "must not be empty", nil)
	}
	if dbc.MaxOpenConns <= 0 {
		return errs.NewConfigValidateError("db", "max_open_conns", "must be more than 0", nil)
	}
	if dbc.MaxIdleConns <= 0 {
		return errs.NewConfigValidateError("db", "max_idle_conns", "must be more than 0", nil)
	}
	if dbc.ConnMaxIdleLifetime <= 0 {
		return errs.NewConfigValidateError("db", "conn_max_idle_lifetime", "must be more than 0", nil)
	}
	if dbc.ConnTimeout <= 0 {
		return errs.NewConfigValidateError("db", "conn_timeout", "must be more than 0", nil)
	}

	return nil
}

// DefaultDBSettingsBuilder db settings with defaults SettingsBuilder
func DefaultDBSettingsBuilder(keyPrefix, flagPrefix string) *SettingsBuilder {
	return NewSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeyDBDriver, TemplateFlagDBDriver, DefaultDBDriver, "%s DB driver name (pgx, postgres, mysql, etc.").
		WithTemplated(TemplateKeyDBMaxOpenConns, TemplateFlagDBMaxOpenConns, DefaultDBMaxOpenConns, "%s DB max open connections").
		WithTemplated(TemplateKeyDBMaxIdleConns, TemplateFlagDBMaxIdleConns, DefaultDBMaxIdleConns, "%s DB max idle connections").
		WithTemplated(TemplateKeyDBMaxIdleLifetime, TemplateFlagDBMaxIdleLifetime, DefaultDBMaxIdleLifetime, "%s DB max idle connection lifetime").
		WithTemplated(TemplateKeyDBConnTimeout, TemplateFlagDBConnTimeout, DefaultDBConnTimeout, "%s DB connection timeout")
}

// FullDBSettingsBuilder db all settings SettingsBuilder
func FullDBSettingsBuilder(keyPrefix, flagPrefix string) *SettingsBuilder {
	return DefaultDBSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeyDBDSN, TemplateFlagDBDSN, "", "%s DB DSN")
}
