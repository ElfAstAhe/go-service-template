package db

import (
	"strings"
	"time"

	"github.com/ElfAstAhe/go-service-template/pkg/config"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// Шаблоны CLI-флагов для низкоуровневых параметров подключения и тюнинга пула реляционной СУБД.
// В плейсхолдер %s подставляется префикс флагов (например, "db" или "pg").
const (
	TemplateFlagDriver              string = "%s-driver"            // CLI-флаг типа SQL-драйвера (pgx, postgres, mysql, sqlite и др.)
	TemplateFlagDSN                 string = "%s-dsn"               // CLI-флаг строки подключения Data Source Name
	TemplateFlagMaxOpenConns        string = "%s-max-open-conns"    // CLI-флаг верхнего лимита открытых соединений с СУБД
	TemplateFlagMaxIdleConns        string = "%s-max-idle-conns"    // CLI-флаг лимита удерживаемых idle-соединений в пуле
	TemplateFlagConnMaxIdleLifetime string = "%s-max-idle-lifetime" // CLI-флаг максимального времени простоя idle-соединения
	TemplateFlagConnMaxLifetime     string = "%s-max-lifetime"      // CLI-флаг максимального времени жизни соединения
)

// Шаблоны строковых ключей конфигурации (Viper/YAML/JSON/TOML/ENV) для параметров реляционной СУБД.
const (
	TemplateKeyDriver              string = "%s.driver"
	TemplateKeyDSN                 string = "%s.dsn"
	TemplateKeyMaxOpenConns        string = "%s.max_open_conns"
	TemplateKeyMaxIdleConns        string = "%s.max_idle_conns"
	TemplateKeyConnMaxIdleLifetime string = "%s.conn_max_idle_lifetime"
	TemplateKeyConnMaxLifetime     string = "%s.conn_max_lifetime"
)

// Значения по умолчанию для пула соединений реляционной базы данных (Prod-Ready конфигурация).
const (
	DefaultDriver              string        = "postgres"       // Имя SQL-драйвера по умолчанию
	DefaultMaxOpenConns        int           = 8                // Верхний лимит одновременно открытых сетевых соединений с СУБД
	DefaultMaxIdleConns        int           = 4                // Лимит удерживаемых простаивающих соединений в пуле
	DefaultConnMaxIdleLifetime time.Duration = 60 * time.Second // Лимит времени жизни idle-сессий для защиты от разрыва балансировщиком
	DefaultConnMaxLifetime     time.Duration = 5 * time.Minute  // Максимальное время жизни соединения с момента создания
)

// Config содержит параметры подключения и настройки пула соединений реляционной СУБД.
type Config struct {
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

// NewConfig создает и инициализирует новый экземпляр [Config] с явно заданными параметрами пула соединений.
func NewConfig(
	driver string,
	dsn string,
	maxOpenConns int,
	maxIdleConns int,
	connMaxIdleLifetime time.Duration,
	connMaxLifetime time.Duration,
) *Config {
	return &Config{
		Driver:              driver,
		DSN:                 dsn,
		MaxOpenConns:        maxOpenConns,
		MaxIdleConns:        maxIdleConns,
		ConnMaxIdleLifetime: connMaxIdleLifetime,
		ConnMaxLifetime:     connMaxLifetime,
	}
}

// DefaultConfig создает экземпляр [Config] со значениями по умолчанию ([DefaultDriver],
// [DefaultMaxOpenConns], [DefaultMaxIdleConns], [DefaultConnMaxIdleLifetime], [DefaultConnMaxLifetime])
// и пустым DSN, требующим явного заполнения.
func DefaultConfig() *Config {
	return NewConfig(
		DefaultDriver,
		"",
		DefaultMaxOpenConns,
		DefaultMaxIdleConns,
		DefaultConnMaxIdleLifetime,
		DefaultConnMaxLifetime,
	)
}

// Validate осуществляет семантическую проверку параметров пула соединений на этапе запуска микросервиса (Bootstrap Phase).
//
// Возвращает ошибку валидации конфигурации, если экземпляр равен nil, не заданы [Config.Driver]
// или [Config.DSN], нарушены лимиты соединений (MaxOpenConns <= 0, MaxIdleConns <= 0,
// MaxIdleConns > MaxOpenConns) либо заданы некорректные таймауты жизни соединений.
func (db *Config) Validate() error {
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

// DefaultConfigSettingsBuilder создает построитель настроек [SettingsBuilder] для опциональных параметров пула БД
// (driver, max_open_conns, max_idle_conns, conn_max_idle_lifetime, conn_max_lifetime) со значениями по умолчанию.
func DefaultConfigSettingsBuilder(keyPrefix, flagPrefix string) *config.SettingsBuilder {
	return config.NewSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeyDriver, TemplateFlagDriver, DefaultDriver, "%s DB driver name (pgx, postgres, mysql, sqlite, etc.)").
		WithTemplated(TemplateKeyMaxOpenConns, TemplateFlagMaxOpenConns, DefaultMaxOpenConns, "%s DB max open connections").
		WithTemplated(TemplateKeyMaxIdleConns, TemplateFlagMaxIdleConns, DefaultMaxIdleConns, "%s DB max idle connections").
		WithTemplated(TemplateKeyConnMaxIdleLifetime, TemplateFlagConnMaxIdleLifetime, DefaultConnMaxIdleLifetime, "%s DB max idle connection lifetime").
		WithTemplated(TemplateKeyConnMaxLifetime, TemplateFlagConnMaxLifetime, DefaultConnMaxLifetime, "%s DB max connection lifetime")
}

// FullConfigSettingsBuilder расширяет [DefaultConfigSettingsBuilder] обязательным параметром строки подключения (DSN)
// для полной регистрации CLI-флагов и ключей конфигурации базы данных.
func FullConfigSettingsBuilder(keyPrefix, flagPrefix string) *config.SettingsBuilder {
	return DefaultConfigSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeyDSN, TemplateFlagDSN, "", "%s DB DSN")
}
