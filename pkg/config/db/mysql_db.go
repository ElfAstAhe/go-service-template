package db

import (
	"time"

	"github.com/ElfAstAhe/go-service-template/pkg/config"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// Шаблоны CLI-флагов для расширенных сетевых параметров подключения к MySQL.
// В плейсхолдер %s подставляется префикс флагов (например, "db" или "mysql").
const (
	// TemplateFlagMySQLConnTimeout задаёт шаблон CLI-флага таймаута установки первичного TCP-соединения.
	TemplateFlagMySQLConnTimeout string = "%s-conn-timeout"
	// TemplateFlagMySQLReadTimeout задаёт шаблон CLI-флага таймаута чтения ответа от сервера MySQL.
	TemplateFlagMySQLReadTimeout string = "%s-read-timeout"
	// TemplateFlagMySQLWriteTimeout задаёт шаблон CLI-флага таймаута записи запроса в сокет MySQL.
	TemplateFlagMySQLWriteTimeout string = "%s-write-timeout"
)

// Шаблоны строковых ключей конфигурации (Viper/YAML/JSON/TOML/ENV) для расширенных параметров MySQL.
const (
	// TemplateKeyMySQLConnTimeout задаёт шаблон ключа конфигурации таймаута установки первичного соединения.
	TemplateKeyMySQLConnTimeout string = "%s.conn_timeout"
	// TemplateKeyMySQLReadTimeout задаёт шаблон ключа конфигурации таймаута чтения из сокета.
	TemplateKeyMySQLReadTimeout string = "%s.read_timeout"
	// TemplateKeyMySQLWriteTimeout задаёт шаблон ключа конфигурации таймаута записи в сокет.
	TemplateKeyMySQLWriteTimeout string = "%s.write_timeout"
)

// Значения по умолчанию для расширенных параметров подключения к MySQL (Prod-Ready конфигурация).
const (
	// DefaultMySQLDriver задаёт имя SQL-драйвера MySQL по умолчанию.
	DefaultMySQLDriver string = "mysql"
	// DefaultMySQLConnTimeout задаёт порог ожидания при первичной установке TCP-сессии с базой данных.
	DefaultMySQLConnTimeout time.Duration = 30 * time.Second
	// DefaultMySQLReadTimeout задаёт порог ожидания чтения данных из сетевого соединения с MySQL.
	DefaultMySQLReadTimeout time.Duration = 30 * time.Second
	// DefaultMySQLWriteTimeout задаёт порог ожидания записи данных в сетевое соединение с MySQL.
	DefaultMySQLWriteTimeout time.Duration = 30 * time.Second
)

// MySQLConfig расширяет базовую конфигурацию пула соединений [Config] специфичными
// для MySQL сетевыми таймаутами подключения и обмена данными.
type MySQLConfig struct {
	*Config `mapstructure:",squash"`
	// ConnTimeout задаёт таймаут ожидания при установке первичного TCP-соединения с MySQL.
	ConnTimeout time.Duration `mapstructure:"conn_timeout" json:"conn_timeout,omitempty" yaml:"conn_timeout,omitempty" toml:"conn_timeout,omitempty"`
	// ReadTimeout задаёт максимальное время ожидания чтения ответа по сетевому сокету MySQL.
	ReadTimeout time.Duration `mapstructure:"read_timeout" json:"read_timeout,omitempty" yaml:"read_timeout,omitempty" toml:"read_timeout,omitempty"`
	// WriteTimeout задаёт максимальное время ожидания записи пакета в сетевой сокет MySQL.
	WriteTimeout time.Duration `mapstructure:"write_timeout" json:"write_timeout,omitempty" yaml:"write_timeout,omitempty" toml:"write_timeout,omitempty"`
}

// NewMySQLConfig создает и инициализирует новый экземпляр [MySQLDBConfig] на основе базовой
// конфигурации [Config] и сетевых таймаутов подключения, чтения и записи.
func NewMySQLConfig(
	conf *Config,
	connTimeout time.Duration,
	readTimeout time.Duration,
	writeTimeout time.Duration,
) *MySQLConfig {
	return &MySQLConfig{
		Config:       conf,
		ConnTimeout:  connTimeout,
		ReadTimeout:  readTimeout,
		WriteTimeout: writeTimeout,
	}
}

// NewDefaultMySQLDBConfig создает экземпляр [MySQLDBConfig], наполненный системными значениями по умолчанию
// ([DefaultConfig] с драйвером [DefaultMySQLDBDriver] и сетевыми таймаутами по умолчанию).
func NewDefaultMySQLDBConfig() *MySQLConfig {
	base := DefaultConfig()
	base.Driver = DefaultMySQLDriver

	return NewMySQLConfig(
		base,
		DefaultMySQLConnTimeout,
		DefaultMySQLReadTimeout,
		DefaultMySQLWriteTimeout,
	)
}

// Validate осуществляет семантическую проверку базовых параметров пула соединений и сетевых таймаутов
// подключения к MySQL на этапе запуска микросервиса (Bootstrap Phase).
//
// Возвращает ошибку валидации конфигурации, если экземпляр или встроенный [Config] равны nil,
// базовые параметры некорректны либо любой из таймаутов (ConnTimeout, ReadTimeout, WriteTimeout) <= 0.
func (my *MySQLConfig) Validate() error {
	if utils.IsNil(my) {
		return errs.NewConfigValidateError("mysql db", "", "config is nil", nil)
	}
	if utils.IsNil(my.Config) {
		return errs.NewConfigValidateError("mysql db", "base", "base config is nil", nil)
	}
	if err := my.Config.Validate(); err != nil {
		return errs.NewConfigValidateError("mysql db", "base", "validation failed", err)
	}
	if my.ConnTimeout <= 0 {
		return errs.NewConfigValidateError("mysql db", "conn_timeout", "must be more than 0", nil)
	}
	if my.ReadTimeout <= 0 {
		return errs.NewConfigValidateError("mysql db", "read_timeout", "must be more than 0", nil)
	}
	if my.WriteTimeout <= 0 {
		return errs.NewConfigValidateError("mysql db", "write_timeout", "must be more than 0", nil)
	}

	return nil
}

// DefaultMySQLSettingsBuilder расширяет [DefaultConfigSettingsBuilder] опциональными сетевыми таймаутами
// подключения к MySQL ([TemplateKeyMySQLDBConnTimeout], [TemplateKeyMySQLDBReadTimeout],
// [TemplateKeyMySQLDBWriteTimeout]) со значениями по умолчанию.
func DefaultMySQLSettingsBuilder(keyPrefix, flagPrefix string) *config.SettingsBuilder {
	return DefaultConfigSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeyMySQLConnTimeout, TemplateFlagMySQLConnTimeout, DefaultMySQLConnTimeout, "%s MySQL connection timeout").
		WithTemplated(TemplateKeyMySQLReadTimeout, TemplateFlagMySQLReadTimeout, DefaultMySQLReadTimeout, "%s MySQL read timeout").
		WithTemplated(TemplateKeyMySQLWriteTimeout, TemplateFlagMySQLWriteTimeout, DefaultMySQLWriteTimeout, "%s MySQL write timeout")
}

// FullMySQLSettingsBuilder расширяет [DefaultMySQLDBSettingsBuilder] обязательным параметром
// строки подключения (DSN) для полной регистрации CLI-флагов и ключей конфигурации MySQL.
func FullMySQLSettingsBuilder(keyPrefix, flagPrefix string) *config.SettingsBuilder {
	return DefaultMySQLSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeyDSN, TemplateFlagDSN, "", "%s MySQL DSN")
}
