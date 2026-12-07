package config

import (
	"time"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// Шаблоны CLI-флагов для расширенных сетевых параметров подключения к PostgreSQL.
// В плейсхолдер %s подставляется префикс флагов (например, "db" или "pg").
const (
	// TemplateFlagPgDBConnTimeout задаёт шаблон CLI-флага таймаута установки первичной сетевой сессии.
	TemplateFlagPgDBConnTimeout string = "%s-conn-timeout"
)

// Шаблоны строковых ключей конфигурации (Viper/YAML/JSON/TOML/ENV) для расширенных параметров PostgreSQL.
const (
	// TemplateKeyPgDBConnTimeout задаёт шаблон ключа конфигурации таймаута установки первичного соединения.
	TemplateKeyPgDBConnTimeout string = "%s.conn_timeout"
)

// Значения по умолчанию для расширенных параметров подключения к PostgreSQL (Prod-Ready конфигурация).
const (
	// DefaultPgDBConnTimeout задаёт порог ожидания при первичной установке TCP-сессии с базой данных.
	DefaultPgDBConnTimeout time.Duration = 30 * time.Second
)

// PgDBConfig расширяет базовую конфигурацию пула соединений [DBConfig] специфичными
// для PostgreSQL сетевыми параметрами подключения.
type PgDBConfig struct {
	*DBConfig `mapstructure:",squash"`
	// ConnTimeout задаёт таймаут ожидания при установке первичного TCP-соединения с PostgreSQL.
	ConnTimeout time.Duration `mapstructure:"conn_timeout" json:"conn_timeout,omitempty" yaml:"conn_timeout,omitempty" toml:"conn_timeout,omitempty"`
}

// NewPgDBConfig создает и инициализирует новый экземпляр [PgDBConfig] на основе базовой
// конфигурации [DBConfig] и таймаута первичного подключения connTimeout.
func NewPgDBConfig(
	conf *DBConfig,
	connTimeout time.Duration,
) *PgDBConfig {
	return &PgDBConfig{
		DBConfig:    conf,
		ConnTimeout: connTimeout,
	}
}

// NewDefaultPgDBConfig создает экземпляр [PgDBConfig], наполненный системными значениями по умолчанию
// ([DefaultDBConfig] и [DefaultPgDBConnTimeout]).
func NewDefaultPgDBConfig() *PgDBConfig {
	return NewPgDBConfig(
		DefaultDBConfig(),
		DefaultPgDBConnTimeout,
	)
}

// Validate осуществляет семантическую проверку базовых параметров пула соединений и таймаута
// подключения к PostgreSQL на этапе запуска микросервиса (Bootstrap Phase).
//
// Возвращает ошибку валидации конфигурации, если экземпляр или встроенный [DBConfig] равны nil,
// базовые параметры некорректны либо [PgDBConfig.ConnTimeout] <= 0.
func (pg *PgDBConfig) Validate() error {
	if utils.IsNil(pg) {
		return errs.NewConfigValidateError("pg db", "config", "config is nil", nil)
	}
	if utils.IsNil(pg.DBConfig) {
		return errs.NewConfigValidateError("pg db", "base", "base config is nil", nil)
	}
	if err := pg.DBConfig.Validate(); err != nil {
		return errs.NewConfigValidateError("pg db", "base", "validation failed", err)
	}
	if pg.ConnTimeout <= 0 {
		return errs.NewConfigValidateError("pg db", "conn_timeout", "must be more than 0", nil)
	}

	return nil
}

// DefaultPgDBSettingsBuilder расширяет [DefaultDBSettingsBuilder] опциональным параметром
// таймаута подключения к PostgreSQL ([TemplateKeyPgDBConnTimeout]) со значением по умолчанию.
func DefaultPgDBSettingsBuilder(keyPrefix, flagPrefix string) *SettingsBuilder {
	return DefaultDBSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeyPgDBConnTimeout, TemplateFlagPgDBConnTimeout, DefaultPgDBConnTimeout, "%s DB connection timeout")
}

// FullPgDBSettingsBuilder расширяет [DefaultPgDBSettingsBuilder] обязательным параметром
// строки подключения (DSN) для полной регистрации CLI-флагов и ключей конфигурации PostgreSQL.
func FullPgDBSettingsBuilder(keyPrefix, flagPrefix string) *SettingsBuilder {
	return DefaultPgDBSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeyDBDSN, TemplateFlagDBDSN, "", "%s DB DSN")
}
