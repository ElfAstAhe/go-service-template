package db

import (
	"time"

	"github.com/ElfAstAhe/go-service-template/pkg/config"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// Шаблоны CLI-флагов для расширенных сетевых параметров подключения к PostgreSQL.
// В плейсхолдер %s подставляется префикс флагов (например, "db" или "pg").
const (
	// TemplateFlagPgConnTimeout задаёт шаблон CLI-флага таймаута установки первичной сетевой сессии.
	TemplateFlagPgConnTimeout string = "%s-conn-timeout"
)

// Шаблоны строковых ключей конфигурации (Viper/YAML/JSON/TOML/ENV) для расширенных параметров PostgreSQL.
const (
	// TemplateKeyPgConnTimeout задаёт шаблон ключа конфигурации таймаута установки первичного соединения.
	TemplateKeyPgConnTimeout string = "%s.conn_timeout"
)

// Значения по умолчанию для расширенных параметров подключения к PostgreSQL (Prod-Ready конфигурация).
const (
	// DefaultPgConnTimeout задаёт порог ожидания при первичной установке TCP-сессии с базой данных.
	DefaultPgConnTimeout time.Duration = 30 * time.Second
)

// PgConfig расширяет базовую конфигурацию пула соединений [Config] специфичными
// для PostgreSQL сетевыми параметрами подключения.
type PgConfig struct {
	*Config `mapstructure:",squash"`
	// ConnTimeout задаёт таймаут ожидания при установке первичного TCP-соединения с PostgreSQL.
	ConnTimeout time.Duration `mapstructure:"conn_timeout" json:"conn_timeout,omitempty" yaml:"conn_timeout,omitempty" toml:"conn_timeout,omitempty"`
}

// NewPgConfig создает и инициализирует новый экземпляр [PgDBConfig] на основе базовой
// конфигурации [Config] и таймаута первичного подключения connTimeout.
func NewPgConfig(
	conf *Config,
	connTimeout time.Duration,
) *PgConfig {
	return &PgConfig{
		Config:      conf,
		ConnTimeout: connTimeout,
	}
}

// NewDefaultPgConfig создает экземпляр [PgDBConfig], наполненный системными значениями по умолчанию
// ([DefaultConfig] и [DefaultPgDBConnTimeout]).
func NewDefaultPgConfig() *PgConfig {
	return NewPgConfig(
		DefaultConfig(),
		DefaultPgConnTimeout,
	)
}

// Validate осуществляет семантическую проверку базовых параметров пула соединений и таймаута
// подключения к PostgreSQL на этапе запуска микросервиса (Bootstrap Phase).
//
// Возвращает ошибку валидации конфигурации, если экземпляр или встроенный [Config] равны nil,
// базовые параметры некорректны либо [PgDBConfig.ConnTimeout] <= 0.
func (pg *PgConfig) Validate() error {
	if utils.IsNil(pg) {
		return errs.NewConfigValidateError("pg db", "config", "config is nil", nil)
	}
	if utils.IsNil(pg.Config) {
		return errs.NewConfigValidateError("pg db", "base", "base config is nil", nil)
	}
	if err := pg.Config.Validate(); err != nil {
		return errs.NewConfigValidateError("pg db", "base", "validation failed", err)
	}
	if pg.ConnTimeout <= 0 {
		return errs.NewConfigValidateError("pg db", "conn_timeout", "must be more than 0", nil)
	}

	return nil
}

// DefaultPgSettingsBuilder расширяет [DefaultConfigSettingsBuilder] опциональным параметром
// таймаута подключения к PostgreSQL ([TemplateKeyPgDBConnTimeout]) со значением по умолчанию.
func DefaultPgSettingsBuilder(keyPrefix, flagPrefix string) *config.SettingsBuilder {
	return DefaultConfigSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeyPgConnTimeout, TemplateFlagPgConnTimeout, DefaultPgConnTimeout, "%s DB connection timeout")
}

// FullPgSettingsBuilder расширяет [DefaultPgSettingsBuilder] обязательным параметром
// строки подключения (DSN) для полной регистрации CLI-флагов и ключей конфигурации PostgreSQL.
func FullPgSettingsBuilder(keyPrefix, flagPrefix string) *config.SettingsBuilder {
	return DefaultPgSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeyDSN, TemplateFlagDSN, "", "%s DB DSN")
}
