package config

import (
	"strings"
	"time"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// Шаблоны CLI-флагов для низкоуровневых параметров подключения и тюнинга пула реляционной СУБД.
// В плейсхолдер %s подставляется префикс флагов (например, "db" или "pg").
const (
	TemplateFlagDBDriver              string = "%s-driver"            // CLI-флаг типа SQL-драйвера (pgx, postgres, mysql, sqlite и др.)
	TemplateFlagDBDSN                 string = "%s-dsn"               // CLI-флаг строки подключения Data Source Name
	TemplateFlagDBMaxOpenConns        string = "%s-max-open-conns"    // CLI-флаг верхнего лимита открытых соединений с СУБД
	TemplateFlagDBMaxIdleConns        string = "%s-max-idle-conns"    // CLI-флаг лимита удерживаемых idle-соединений в пуле
	TemplateFlagDBConnMaxIdleLifetime string = "%s-max-idle-lifetime" // CLI-флаг максимального времени простоя idle-соединения
	TemplateFlagDBConnMaxLifetime     string = "%s-max-lifetime"      // CLI-флаг максимального времени жизни соединения
)

// Шаблоны строковых ключей конфигурации (Viper/YAML/JSON/TOML/ENV) для параметров реляционной СУБД.
const (
	TemplateKeyDBDriver              string = "%s.driver"
	TemplateKeyDBDSN                 string = "%s.dsn"
	TemplateKeyDBMaxOpenConns        string = "%s.max_open_conns"
	TemplateKeyDBMaxIdleConns        string = "%s.max_idle_conns"
	TemplateKeyDBConnMaxIdleLifetime string = "%s.conn_max_idle_lifetime"
	TemplateKeyDBConnMaxLifetime     string = "%s.conn_max_lifetime"
)

// Значения по умолчанию для пула соединений реляционной базы данных (Prod-Ready конфигурация).
const (
	DefaultDBDriver              string        = "postgres"       // Имя SQL-драйвера по умолчанию
	DefaultDBMaxOpenConns        int           = 8                // Верхний лимит одновременно открытых сетевых соединений с СУБД
	DefaultDBMaxIdleConns        int           = 4                // Лимит удерживаемых простаивающих соединений в пуле
	DefaultDBConnMaxIdleLifetime time.Duration = 60 * time.Second // Лимит времени жизни idle-сессий для защиты от разрыва балансировщиком
	DefaultDBConnMaxLifetime     time.Duration = 5 * time.Minute  // Максимальное время жизни соединения с момента создания
)

// DBConfig содержит параметры подключения и настройки пула соединений реляционной СУБД.
type DBConfig struct {
	// Driver задаёт имя используемого SQL-драйвера (например, "pgx", "postgres", "mysql", "sqlite").
	Driver string `mapstructure:"driver" json:"driver,omitempty" yaml:"driver,omitempty" toml:"driver,omitempty"`
	// DSN задаёт строку подключения к базе данных (Data Source Name).
	DSN string `mapstructure:"dsn" json:"dsn,omitempty" yaml:"dsn,omitempty" toml:"dsn,omitempty"`
	// MaxOpenConns задаёт максимальное количество одновременно открытых соединений с базой данных.
	MaxOpenConns int `mapstructure:"max_open_conns" json:"max_open_conns,omitempty" yaml:"max_open_conns,omitempty" toml:"max_open_conns,omitempty"`
	// MaxIdleConns задаёт максимальное количество простаивающих (idle) соединений, удерживаемых в пуле.
	MaxIdleConns int `mapstructure:"max_idle_conns" json:"max_idle_conns,omitempty" yaml:"max_idle_conns,omitempty" toml:"max_idle_conns,omitempty"`
	// ConnMaxIdleLifetime задаёт максимальное время простоя соединения перед его закрытием.
	ConnMaxIdleLifetime time.Duration `mapstructure:"conn_max_idle_lifetime" json:"conn_max_idle_lifetime,omitempty" yaml:"conn_max_idle_lifetime,omitempty" toml:"conn_max_idle_lifetime,omitempty"`
	// ConnMaxLifetime задаёт максимальное время жизни соединения с момента его создания (0 — без ограничения).
	ConnMaxLifetime time.Duration `mapstructure:"conn_max_lifetime" json:"conn_max_lifetime,omitempty" yaml:"conn_max_lifetime,omitempty" toml:"conn_max_lifetime,omitempty"`
}

// NewDBConfig создает и инициализирует новый экземпляр [DBConfig] с явно заданными параметрами пула соединений.
func NewDBConfig(
	driver string,
	dsn string,
	maxOpenConns int,
	maxIdleConns int,
	connMaxIdleLifetime time.Duration,
	connMaxLifetime time.Duration,
) *DBConfig {
	return &DBConfig{
		Driver:              driver,
		DSN:                 dsn,
		MaxOpenConns:        maxOpenConns,
		MaxIdleConns:        maxIdleConns,
		ConnMaxIdleLifetime: connMaxIdleLifetime,
		ConnMaxLifetime:     connMaxLifetime,
	}
}

// DefaultDBConfig создает экземпляр [DBConfig] со значениями по умолчанию ([DefaultDBDriver],
// [DefaultDBMaxOpenConns], [DefaultDBMaxIdleConns], [DefaultDBConnMaxIdleLifetime], [DefaultDBConnMaxLifetime])
// и пустым DSN, требующим явного заполнения.
func DefaultDBConfig() *DBConfig {
	return NewDBConfig(
		DefaultDBDriver,
		"",
		DefaultDBMaxOpenConns,
		DefaultDBMaxIdleConns,
		DefaultDBConnMaxIdleLifetime,
		DefaultDBConnMaxLifetime,
	)
}

// Validate осуществляет семантическую проверку параметров пула соединений на этапе запуска микросервиса (Bootstrap Phase).
//
// Возвращает ошибку валидации конфигурации, если экземпляр равен nil, не заданы [DBConfig.Driver]
// или [DBConfig.DSN], нарушены лимиты соединений (MaxOpenConns <= 0, MaxIdleConns <= 0,
// MaxIdleConns > MaxOpenConns) либо заданы некорректные таймауты жизни соединений.
func (db *DBConfig) Validate() error {
	if utils.IsNil(db) {
		return errs.NewConfigValidateError("db", "config", "config is nil", nil)
	}
	if strings.TrimSpace(db.Driver) == "" {
		return errs.NewConfigValidateError("db", "driver", "must not be empty", nil)
	}
	if strings.TrimSpace(db.DSN) == "" {
		return errs.NewConfigValidateError("db", "dsn", "must not be empty", nil)
	}
	if db.MaxOpenConns <= 0 {
		return errs.NewConfigValidateError("db", "max_open_conns", "must be more than 0", nil)
	}
	if db.MaxIdleConns <= 0 {
		return errs.NewConfigValidateError("db", "max_idle_conns", "must be more than 0", nil)
	}
	if db.ConnMaxIdleLifetime <= 0 {
		return errs.NewConfigValidateError("db", "conn_max_idle_lifetime", "must be more than 0", nil)
	}
	if db.ConnMaxLifetime < 0 {
		return errs.NewConfigValidateError("db", "conn_max_lifetime", "connection max lifetime must be greater than or equal to 0", nil)
	}
	if db.MaxIdleConns > db.MaxOpenConns {
		return errs.NewConfigValidateError("db", "max_idle_conns", "max idle connections must not exceed max open connections", nil)
	}

	return nil
}

// DefaultDBSettingsBuilder создает построитель настроек [SettingsBuilder] для опциональных параметров пула БД
// (driver, max_open_conns, max_idle_conns, conn_max_idle_lifetime, conn_max_lifetime) со значениями по умолчанию.
func DefaultDBSettingsBuilder(keyPrefix, flagPrefix string) *SettingsBuilder {
	return NewSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeyDBDriver, TemplateFlagDBDriver, DefaultDBDriver, "%s DB driver name (pgx, postgres, mysql, sqlite, etc.)").
		WithTemplated(TemplateKeyDBMaxOpenConns, TemplateFlagDBMaxOpenConns, DefaultDBMaxOpenConns, "%s DB max open connections").
		WithTemplated(TemplateKeyDBMaxIdleConns, TemplateFlagDBMaxIdleConns, DefaultDBMaxIdleConns, "%s DB max idle connections").
		WithTemplated(TemplateKeyDBConnMaxIdleLifetime, TemplateFlagDBConnMaxIdleLifetime, DefaultDBConnMaxIdleLifetime, "%s DB max idle connection lifetime").
		WithTemplated(TemplateKeyDBConnMaxLifetime, TemplateFlagDBConnMaxLifetime, DefaultDBConnMaxLifetime, "%s DB max connection lifetime")
}

// FullDBSettingsBuilder расширяет [DefaultDBSettingsBuilder] обязательным параметром строки подключения (DSN)
// для полной регистрации CLI-флагов и ключей конфигурации базы данных.
func FullDBSettingsBuilder(keyPrefix, flagPrefix string) *SettingsBuilder {
	return DefaultDBSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeyDBDSN, TemplateFlagDBDSN, "", "%s DB DSN")
}
