package broker

import (
	"strings"
	"time"

	"github.com/ElfAstAhe/go-service-template/pkg/config"
	"github.com/ElfAstAhe/go-service-template/pkg/config/auth"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
)

// flags template
const (
	// TemplateFlagAMQPConnectorURL Сетевой адрес брокера AMQP v1.0
	TemplateFlagAMQPConnectorURL string = "%s-acon-url"
	// TemplateFlagAMQPConnectorUsername пользователь
	TemplateFlagAMQPConnectorUsername string = "%s-acon-username"
	// TemplateFlagAMQPConnectorPassword пароль
	//nolint:gosec // G101 : это флаги (параметры)
	TemplateFlagAMQPConnectorPassword string = "%s-acon-password"
	// TemplateFlagAMQPConnectorConnectTimeout Лимит времени на установку TCP-сессии
	TemplateFlagAMQPConnectorConnectTimeout string = "%s-acon-connect-timeout"
	// TemplateFlagAMQPConnectorIdleTimeout Лимит удержания простаивающего канала со стороны ОС
	TemplateFlagAMQPConnectorIdleTimeout string = "%s-acon-idle-timeout"
	// TemplateFlagAMQPConnectorWriteTimeout Лимит времени на запись фрейма в брокер
	TemplateFlagAMQPConnectorWriteTimeout string = "%s-acon-write-timeout"
	// TemplateFlagAMQPConnectorShutdownTimeout Лимит времени на мягкое освобождение ресурсов канала
	TemplateFlagAMQPConnectorShutdownTimeout string = "%s-acon-shutdown-timeout"
)

// keys template
const (
	// TemplateKeyAMQPConnectorURL Сетевой адрес брокера AMQP v1.0
	TemplateKeyAMQPConnectorURL string = "%s.url"
	// TemplateKeyAMQPConnectorConnectTimeout Лимит времени на установку TCP-сессии
	TemplateKeyAMQPConnectorConnectTimeout string = "%s.connect_timeout"
	// TemplateKeyAMQPConnectorIdleTimeout Лимит удержания простаивающего канала со стороны ОС
	TemplateKeyAMQPConnectorIdleTimeout string = "%s.idle_timeout"
	// TemplateKeyAMQPConnectorWriteTimeout Лимит времени на запись фрейма в брокер
	TemplateKeyAMQPConnectorWriteTimeout string = "%s.write_timeout"
	// TemplateKeyAMQPConnectorShutdownTimeout Лимит времени на мягкое освобождение ресурсов канала
	TemplateKeyAMQPConnectorShutdownTimeout string = "%s.shutdown_timeout"
)

// ====================================================================
// amqp connector
// ====================================================================
// Настройки по умолчанию для сетевого пула соединений брокеров сообщений по протоколу AMQP 0-9-1.
const (
	DefaultAMQPConnectorURL             string        = "amqp://localhost:5672/" // Сетевой адрес брокера AMQP v1.0 по умолчанию
	DefaultAMQPConnectorConnectTimeout  time.Duration = 10 * time.Second         // Лимит времени на установку TCP-сессии
	DefaultAMQPConnectorWriteTimeout    time.Duration = 10 * time.Second         // Лимит времени на запись фрейма в брокер
	DefaultAMQPConnectorIdleTimeout     time.Duration = 30 * time.Second         // Лимит удержания простаивающего канала со стороны ОС
	DefaultAMQPConnectorShutdownTimeout time.Duration = 15 * time.Second         // Лимит времени на мягкое освобождение ресурсов канала
)

// AMQPConnectorConfig connector configuration
//
// Инкапсулирует конфигурационные параметры низкоуровневого сетевого подключения (Connector)
// к брокерам сообщений по протоколу AMQP 0-9-1 (RabbitMQ). Вынесение операционных таймаутов
// в дельту конфигурации является обязательным требованием для обеспечения отказоустойчивости.
type AMQPConnectorConfig struct {
	// host,port
	URL string `mapstructure:"url" json:"url,omitempty" yaml:"url,omitempty"` // Хост и порт брокера (например, "localhost:5672")
	// security
	Creds *auth.BasicCredentialConfig `mapstructure:"creds" json:"creds,omitempty" yaml:"creds,omitempty"`

	// Сетевые таймауты отправителя (Prod Way)
	ConnectTimeout  time.Duration `mapstructure:"connect_timeout" json:"connect_timeout,omitempty" yaml:"connect_timeout,omitempty" toml:"connect_timeout,omitempty"`
	IdleTimeout     time.Duration `mapstructure:"idle_timeout" json:"idle_timeout,omitempty" yaml:"idle_timeout,omitempty" toml:"idle_timeout,omitempty"`
	WriteTimeout    time.Duration `mapstructure:"write_timeout" json:"write_timeout,omitempty" yaml:"write_timeout,omitempty" toml:"write_timeout,omitempty"`
	ShutdownTimeout time.Duration `mapstructure:"shutdown_timeout" json:"shutdown_timeout,omitempty" yaml:"shutdown_timeout,omitempty" toml:"shutdown_timeout,omitempty"`
}

// NewAMQPConnectorConfig конструктор
func NewAMQPConnectorConfig(
	url string,
	creds *auth.BasicCredentialConfig,
	connectTimeout time.Duration,
	IdleTimeout time.Duration,
	writeTimeout time.Duration,
	shutdownTimeout time.Duration,
) *AMQPConnectorConfig {
	return &AMQPConnectorConfig{
		URL:             url,
		Creds:           creds,
		ConnectTimeout:  connectTimeout,
		ShutdownTimeout: shutdownTimeout,
		WriteTimeout:    writeTimeout,
		IdleTimeout:     IdleTimeout,
	}
}

// NewDefaultAMQPConnectorConfig конструктор default настроек
func NewDefaultAMQPConnectorConfig() *AMQPConnectorConfig {
	return NewAMQPConnectorConfig(
		DefaultAMQPConnectorURL,
		auth.NewDefaultBasicCredentialConfig(),
		DefaultAMQPConnectorConnectTimeout,
		DefaultAMQPConnectorIdleTimeout,
		DefaultAMQPConnectorWriteTimeout,
		DefaultAMQPConnectorShutdownTimeout,
	)
}

// Validate осуществляет семантическую проверку параметров конфигурации на этапе стартапа (Bootstrap Phase).
// Защищает рантайм от запуска коннектора с некорректными, пустыми или отрицательными сетевыми таймаутами.
func (cc *AMQPConnectorConfig) Validate() error {
	if strings.TrimSpace(cc.URL) == "" {
		return errs.NewConfigValidateError("amqp connector", "URL", "empty", nil)
	}
	if cc.ConnectTimeout <= 0 {
		return errs.NewConfigValidateError("amqp connector", "ConnectTimeout", "less than 0", nil)
	}
	if cc.ShutdownTimeout <= 0 {
		return errs.NewConfigValidateError("amqp connector", "ShutdownTimeout", "less than 0", nil)
	}
	if cc.WriteTimeout <= 0 {
		return errs.NewConfigValidateError("amqp connector", "WriteTimeout", "less than 0", nil)
	}
	if cc.IdleTimeout <= 0 {
		return errs.NewConfigValidateError("amqp connector", "IdleTimeout", "less than 0", nil)
	}

	return nil
}

// DefaultAMQPConnectorSettingsBuilder AMQP Connector settings with defaults SettingsBuilder
func DefaultAMQPConnectorSettingsBuilder(keyPrefix, flagPrefix string) *config.SettingsBuilder {
	return config.NewSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeyAMQPConnectorURL, TemplateFlagAMQPConnectorURL, DefaultAMQPConnectorURL, "%s AMQP server URL").
		WithTemplated(TemplateKeyAMQPConnectorConnectTimeout, TemplateFlagAMQPConnectorConnectTimeout, DefaultAMQPConnectorConnectTimeout, "%s AMQP connect timeout").
		WithTemplated(TemplateKeyAMQPConnectorIdleTimeout, TemplateFlagAMQPConnectorIdleTimeout, DefaultAMQPConnectorIdleTimeout, "%s AMQP idle timeout").
		WithTemplated(TemplateKeyAMQPConnectorWriteTimeout, TemplateFlagAMQPConnectorWriteTimeout, DefaultAMQPConnectorWriteTimeout, "%s AMQP write timeout").
		WithTemplated(TemplateKeyAMQPConnectorShutdownTimeout, TemplateFlagAMQPConnectorShutdownTimeout, DefaultAMQPConnectorShutdownTimeout, "%s AMQP shutdown timeout")
}

// FullAMQPConnectorSettingsBuilder AMQP Connector all settings SettingsBuilder
func FullAMQPConnectorSettingsBuilder(keyPrefix, flagPrefix string) *config.SettingsBuilder {
	return DefaultAMQPConnectorSettingsBuilder(keyPrefix, flagPrefix).
		WithSubBuilder(config.NewSettingsBuilder("creds", "").
			WithTemplated(auth.TemplateKeyBasicCredsUsername, TemplateFlagAMQPConnectorUsername, "", "%s AMQP server username").
			WithTemplated(auth.TemplateKeyBasicCredsPassword, TemplateFlagAMQPConnectorPassword, "", "%s AMQP server password"))
}
