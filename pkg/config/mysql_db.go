package config

import (
	"time"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// Шаблоны CLI-флагов для расширенных сетевых параметров подключения к MySQL.
// В плейсхолдер %s подставляется префикс флагов (например, "db" или "mysql").
const (
	// TemplateFlagMySQLDBConnTimeout задаёт шаблон CLI-флага таймаута установки первичного TCP-соединения.
	TemplateFlagMySQLDBConnTimeout string = "%s-conn-timeout"
	// TemplateFlagMySQLDBReadTimeout задаёт шаблон CLI-флага таймаута чтения ответа от сервера MySQL.
	TemplateFlagMySQLDBReadTimeout string = "%s-read-timeout"
	// TemplateFlagMySQLDBWriteTimeout задаёт шаблон CLI-флага таймаута записи запроса в сокет MySQL.
	TemplateFlagMySQLDBWriteTimeout string = "%s-write-timeout"
)

// Шаблоны строковых ключей конфигурации (Viper/YAML/JSON/TOML/ENV) для расширенных параметров MySQL.
const (
	// TemplateKeyMySQLDBConnTimeout задаёт шаблон ключа конфигурации таймаута установки первичного соединения.
	TemplateKeyMySQLDBConnTimeout string = "%s.conn_timeout"
	// TemplateKeyMySQLDBReadTimeout задаёт шаблон ключа конфигурации таймаута чтения из сокета.
	TemplateKeyMySQLDBReadTimeout string = "%s.read_timeout"
	// TemplateKeyMySQLDBWriteTimeout задаёт шаблон ключа конфигурации таймаута записи в сокет.
	TemplateKeyMySQLDBWriteTimeout string = "%s.write_timeout"
)

// Значения по умолчанию для расширенных параметров подключения к MySQL (Prod-Ready конфигурация).
const (
	// DefaultMySQLDBDriver задаёт имя SQL-драйвера MySQL по умолчанию.
	DefaultMySQLDBDriver string = "mysql"
	// DefaultMySQLDBConnTimeout задаёт порог ожидания при первичной установке TCP-сессии с базой данных.
	DefaultMySQLDBConnTimeout time.Duration = 30 * time.Second
	// DefaultMySQLDBReadTimeout задаёт порог ожидания чтения данных из сетевого соединения с MySQL.
	DefaultMySQLDBReadTimeout time.Duration = 30 * time.Second
	// DefaultMySQLDBWriteTimeout задаёт порог ожидания записи данных в сетевое соединение с MySQL.
	DefaultMySQLDBWriteTimeout time.Duration = 30 * time.Second
)

// MySQLDBConfig расширяет базовую конфигурацию пула соединений [DBConfig] специфичными
// для MySQL сетевыми таймаутами подключения и обмена данными.
type MySQLDBConfig struct {
	*DBConfig `mapstructure:",squash"`
	// ConnTimeout задаёт таймаут ожидания при установке первичного TCP-соединения с MySQL.
	ConnTimeout time.Duration `mapstructure:"conn_timeout" json:"conn_timeout,omitempty" yaml:"conn_timeout,omitempty" toml:"conn_timeout,omitempty"`
	// ReadTimeout задаёт максимальное время ожидания чтения ответа по сетевому сокету MySQL.
	ReadTimeout time.Duration `mapstructure:"read_timeout" json:"read_timeout,omitempty" yaml:"read_timeout,omitempty" toml:"read_timeout,omitempty"`
	// WriteTimeout задаёт максимальное время ожидания записи пакета в сетевой сокет MySQL.
	WriteTimeout time.Duration `mapstructure:"write_timeout" json:"write_timeout,omitempty" yaml:"write_timeout,omitempty" toml:"write_timeout,omitempty"`
}

// NewMySQLDBConfig создает и инициализирует новый экземпляр [MySQLDBConfig] на основе базовой
// конфигурации [DBConfig] и сетевых таймаутов подключения, чтения и записи.
func NewMySQLDBConfig(
	conf *DBConfig,
	connTimeout time.Duration,
	readTimeout time.Duration,
	writeTimeout time.Duration,
) *MySQLDBConfig {
	return &MySQLDBConfig{
		DBConfig:     conf,
		ConnTimeout:  connTimeout,
		ReadTimeout:  readTimeout,
		WriteTimeout: writeTimeout,
	}
}

// NewDefaultMySQLDBConfig создает экземпляр [MySQLDBConfig], наполненный системными значениями по умолчанию
// ([DefaultDBConfig] с драйвером [DefaultMySQLDBDriver] и сетевыми таймаутами по умолчанию).
func NewDefaultMySQLDBConfig() *MySQLDBConfig {
	base := DefaultDBConfig()
	base.Driver = DefaultMySQLDBDriver

	return NewMySQLDBConfig(
		base,
		DefaultMySQLDBConnTimeout,
		DefaultMySQLDBReadTimeout,
		DefaultMySQLDBWriteTimeout,
	)
}

// Validate осуществляет семантическую проверку базовых параметров пула соединений и сетевых таймаутов
// подключения к MySQL на этапе запуска микросервиса (Bootstrap Phase).
//
// Возвращает ошибку валидации конфигурации, если экземпляр или встроенный [DBConfig] равны nil,
// базовые параметры некорректны либо любой из таймаутов (ConnTimeout, ReadTimeout, WriteTimeout) <= 0.
func (my *MySQLDBConfig) Validate() error {
	if utils.IsNil(my) {
		return errs.NewConfigValidateError("mysql db", "", "config is nil", nil)
	}
	if utils.IsNil(my.DBConfig) {
		return errs.NewConfigValidateError("mysql db", "base", "base config is nil", nil)
	}
	if err := my.DBConfig.Validate(); err != nil {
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

// DefaultMySQLDBSettingsBuilder расширяет [DefaultDBSettingsBuilder] опциональными сетевыми таймаутами
// подключения к MySQL ([TemplateKeyMySQLDBConnTimeout], [TemplateKeyMySQLDBReadTimeout],
// [TemplateKeyMySQLDBWriteTimeout]) со значениями по умолчанию.
func DefaultMySQLDBSettingsBuilder(keyPrefix, flagPrefix string) *SettingsBuilder {
	return DefaultDBSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeyMySQLDBConnTimeout, TemplateFlagMySQLDBConnTimeout, DefaultMySQLDBConnTimeout, "%s MySQL connection timeout").
		WithTemplated(TemplateKeyMySQLDBReadTimeout, TemplateFlagMySQLDBReadTimeout, DefaultMySQLDBReadTimeout, "%s MySQL read timeout").
		WithTemplated(TemplateKeyMySQLDBWriteTimeout, TemplateFlagMySQLDBWriteTimeout, DefaultMySQLDBWriteTimeout, "%s MySQL write timeout")
}

// FullMySQLDBSettingsBuilder расширяет [DefaultMySQLDBSettingsBuilder] обязательным параметром
// строки подключения (DSN) для полной регистрации CLI-флагов и ключей конфигурации MySQL.
func FullMySQLDBSettingsBuilder(keyPrefix, flagPrefix string) *SettingsBuilder {
	return DefaultMySQLDBSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeyDBDSN, TemplateFlagDBDSN, "", "%s MySQL DSN")
}
