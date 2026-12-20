package transport

import (
	"os"
	"time"

	"github.com/ElfAstAhe/go-service-template/pkg/config"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// CLI-флаги для настройки HTTP/REST веб-сервера (размеры тела запросов, TLS и таймауты).
//
//nolint:gosec // G101 : это флаги (параметры)
const (
	TemplateFlagHTTPAddress            string = "%s-address"               // CLI-флаг сетевого адреса HTTP слушателя
	TemplateFlagHTTPReadTimeout        string = "%s-read-timeout"          // CLI-флаг лимита времени чтения заголовков и боди запроса
	TemplateFlagHTTPReadHeaderTimeout  string = "%s-read-header-timeout"   // CLI-флаг
	TemplateFlagHTTPWriteTimeout       string = "%s-write-timeout"         // CLI-флаг лимита времени записи байт ответа клиенту
	TemplateFlagHTTPIdleTimeout        string = "%s-idle-timeout"          // CLI-флаг лимита времени простоя Keep-Alive HTTP сессий
	TemplateFlagHTTPShutdownTimeout    string = "%s-shutdown-timeout"      // CLI-флаг таймаута мягкого гашения HTTP сервера
	TemplateFlagHTTPPrivateKeyPath     string = "%s-private-key-path"      // CLI-флаг пути к приватному ключу шифрования TLS
	TemplateFlagHTTPCertificatePath    string = "%s-certificate-path"      // CLI-флаг пути к SSL/TLS сертификату веб-сервера
	TemplateFlagHTTPSecure             string = "%s-secure"                // CLI-флаг активации защищенного режима HTTPS (true/false)
	TemplateFlagHTTPMaxRequestBodySize string = "%s-max-request-body-size" // CLI-флаг ограничения размера боди (Защита от DOS)
	TemplateFlagHTTPMaxHeaderBytes     string = "%s-max-header-bytes"      // CLI-флаг
	TemplateFlagHTTPStrict             string = "%s-strict"
)

// Строковые ключи Viper-маппинга для иерархического связывания параметров HTTP/REST сервера.
//
//nolint:gosec // G101 : это ключи
const (
	TemplateKeyHTTPAddress            string = "%s.address"
	TemplateKeyHTTPReadTimeout        string = "%s.read_timeout"
	TemplateKeyHTTPReadHeaderTimeout  string = "%s.read_header_timeout"
	TemplateKeyHTTPWriteTimeout       string = "%s.write_timeout"
	TemplateKeyHTTPIdleTimeout        string = "%s.idle_timeout"
	TemplateKeyHTTPShutdownTimeout    string = "%s.shutdown_timeout"
	TemplateKeyHTTPPrivateKeyPath     string = "%s.private_key_path"
	TemplateKeyHTTPCertificatePath    string = "%s.certificate_path"
	TemplateKeyHTTPSecure             string = "%s.secure"
	TemplateKeyHTTPMaxRequestBodySize string = "%s.max_request_body_size"
	TemplateKeyHTTPMaxHeaderBytes     string = "%s.max_header_bytes"
	TemplateKeyHTTPStrict             string = "%s.strict"
)

// Константные лимиты и дефолты HTTP/REST веб-сервера.
const (
	DefaultHTTPAddress            string        = "localhost:8080" // Сетевой интерфейс и порт по умолчанию для REST-API
	DefaultHTTPSecure             bool          = false            // Отключение HTTPS по умолчанию (Plain HTTP текстовый режим)
	DefaultHTTPReadTimeout        time.Duration = 5 * time.Second  // Порог ожидания при чтении заголовков и боди входящего запроса
	DefaultHTTPReadHeaderTimeout  time.Duration = 5 * time.Second
	DefaultHTTPWriteTimeout       time.Duration = 5 * time.Second  // Порог ожидания при передаче байт ответа обратно клиенту
	DefaultHTTPIdleTimeout        time.Duration = 30 * time.Second // Порог удержания сокета в режиме ожидания нового Keep-Alive запроса
	DefaultHTTPShutdownTimeout    time.Duration = 15 * time.Second // Лимит времени на доваривание запросов при Graceful Shutdown сервера
	DefaultHTTPMaxRequestBodySize int           = 1024 * 1024 * 4  // Верхний жесткий лимит тела HTTP запроса — 4MB (Защита от OOM)
	DefaultHTTPMaxHeaderBytes     int           = 1024 * 1024
	DefaultHTTPStrict             bool          = false
)

// HTTPConfig — настройки сервера и таймауты
//
// Инкапсулирует конфигурационные параметры HTTP/REST веб-сервера, включая адресацию,
// лимиты размеров входящего трафика, сетевые таймауты сокетов и параметры шифрования TLS.
type HTTPConfig struct {
	Address            string        `mapstructure:"address" json:"address,omitempty" yaml:"address,omitempty" toml:"address,omitempty"`
	ReadTimeout        time.Duration `mapstructure:"read_timeout" json:"read_timeout,omitempty" yaml:"read_timeout,omitempty" toml:"read_timeout,omitempty"`
	ReadHeaderTimeout  time.Duration `mapstructure:"read_header_timeout" json:"read_header_timeout,omitempty" yaml:"read_header_timeout,omitempty" toml:"read_header_timeout,omitempty"`
	WriteTimeout       time.Duration `mapstructure:"write_timeout" json:"write_timeout,omitempty" yaml:"write_timeout,omitempty" toml:"write_timeout,omitempty"`
	IdleTimeout        time.Duration `mapstructure:"idle_timeout" json:"idle_timeout,omitempty" yaml:"idle_timeout,omitempty" toml:"idle_timeout,omitempty"`
	ShutdownTimeout    time.Duration `mapstructure:"shutdown_timeout" json:"shutdown_timeout,omitempty" yaml:"shutdown_timeout,omitempty" toml:"shutdown_timeout,omitempty"`
	PrivateKeyPath     string        `mapstructure:"private_key_path" json:"private_key_path,omitempty" yaml:"private_key_path,omitempty" toml:"private_key_path,omitempty"`
	CertificatePath    string        `mapstructure:"certificate_path" json:"certificate_path,omitempty" yaml:"certificate_path,omitempty" toml:"certificate_path,omitempty"`
	Secure             bool          `mapstructure:"secure" json:"secure,omitempty" yaml:"secure,omitempty" toml:"secure,omitempty"`
	MaxRequestBodySize int           `mapstructure:"max_request_body_size" json:"max_request_body_size,omitempty" yaml:"max_request_body_size,omitempty" toml:"max_request_body_size,omitempty"`
	MaxHeaderBytes     int           `mapstructure:"max_header_bytes" json:"max_header_bytes,omitempty" yaml:"max_header_bytes,omitempty" toml:"max_header_bytes,omitempty"`
	Strict             bool          `mapstructure:"strict" json:"strict,omitempty" yaml:"strict,omitempty" toml:"strict,omitempty"`
	CORS               *CORSConfig   `mapstructure:"cors" json:"cors,omitempty" yaml:"cors,omitempty" toml:"cors,omitempty"`
}

// NewHTTPConfig конструктор
func NewHTTPConfig(
	address string,
	readTimeout time.Duration,
	readHeaderTimeout time.Duration,
	writeTimeout time.Duration,
	idleTimeout time.Duration,
	shutdownTimeout time.Duration,
	privateKeyPath string,
	certificatePath string,
	secure bool,
	maxRequestBodySize int,
	maxHeaderBytes int,
	strict bool,
	cors *CORSConfig,
) *HTTPConfig {
	return &HTTPConfig{
		Address:            address,
		ReadTimeout:        readTimeout,
		ReadHeaderTimeout:  readHeaderTimeout,
		WriteTimeout:       writeTimeout,
		IdleTimeout:        idleTimeout,
		ShutdownTimeout:    shutdownTimeout,
		PrivateKeyPath:     privateKeyPath,
		CertificatePath:    certificatePath,
		Secure:             secure,
		MaxRequestBodySize: maxRequestBodySize,
		MaxHeaderBytes:     maxHeaderBytes,
		Strict:             strict,
		CORS:               cors,
	}
}

// NewDefaultHTTPConfig конструктор настроек по умолчанию
func NewDefaultHTTPConfig() *HTTPConfig {
	return NewHTTPConfig(
		"",
		DefaultHTTPReadTimeout,
		DefaultHTTPReadHeaderTimeout,
		DefaultHTTPWriteTimeout,
		DefaultHTTPIdleTimeout,
		DefaultHTTPShutdownTimeout,
		"",
		"",
		DefaultHTTPSecure,
		DefaultHTTPMaxRequestBodySize,
		DefaultHTTPMaxHeaderBytes,
		DefaultHTTPStrict,
		NewDefaultCORSConfig(),
	)
}

// Validate осуществляет семантическую и системную валидацию параметров HTTP-транспорта на этапе запуска (Bootstrap Phase).
// Полностью пресекает попытки запуска веб-интерфейса с незаданными адресами, несмонтированными TLS-ключами или невалидными таймаутами.
func (hc *HTTPConfig) Validate() error {
	if hc.Address == "" {
		return errs.NewConfigValidateError("http", "address", "must not be empty", nil)
	}
	if hc.ReadTimeout <= 0 {
		return errs.NewConfigValidateError("http", "read_timeout", "must be greater than zero", nil)
	}
	if hc.ReadHeaderTimeout < 0 {
		return errs.NewInvalidArgumentError("read_header_timeout", "must be greater or equal than zero")
	}
	if hc.WriteTimeout <= 0 {
		return errs.NewConfigValidateError("http", "write_timeout", "must be greater than zero", nil)
	}
	if hc.IdleTimeout <= 0 {
		return errs.NewConfigValidateError("http", "idle_timeout", "must be greater than zero", nil)
	}
	if hc.ShutdownTimeout <= 0 {
		return errs.NewConfigValidateError("http", "shutdown_timeout", "must be greater than zero", nil)
	}
	if hc.Secure {
		if hc.PrivateKeyPath == "" {
			return errs.NewConfigValidateError("http", "private_key_path", "must not be empty", nil)
		}
		if hc.CertificatePath == "" {
			return errs.NewConfigValidateError("http", "certificate_path", "must not be empty", nil)
		}
		// Проактивно проверяем доступность и целостность ключевой пары в файловой системе (Fail-Fast паттерн)
		if _, err := os.Stat(hc.PrivateKeyPath); err != nil {
			return errs.NewConfigValidateError("http", "private_key_path", "must be a valid path", err)
		}
		if _, err := os.Stat(hc.CertificatePath); err != nil {
			return errs.NewConfigValidateError("http", "certificate_path", "must be a valid path", err)
		}
	}
	if hc.MaxRequestBodySize < 0 {
		return errs.NewConfigValidateError("http", "max_request_body_size", "must be greater or equal than zero", nil)
	}
	if hc.MaxHeaderBytes < 0 {
		return errs.NewInvalidArgumentError("max_header_bytes", "must be greater or equal than zero")
	}
	// CORS
	if !utils.IsNil(hc.CORS) {
		if err := hc.CORS.Validate(); err != nil {
			return errs.NewConfigValidateError("http", "cors", "validation failed", err)
		}
	}

	return nil
}

// DefaultHTTPSettingsBuilder HTTP settings with defaults SettingsBuilder
func DefaultHTTPSettingsBuilder(keyPrefix string, flagPrefix string) *config.SettingsBuilder {
	return config.NewSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeyHTTPAddress, TemplateFlagHTTPAddress, DefaultHTTPAddress, "%s HTTP address").
		WithTemplated(TemplateKeyHTTPReadTimeout, TemplateFlagHTTPReadTimeout, DefaultHTTPReadTimeout, "%s HTTP read timeout").
		WithTemplated(TemplateKeyHTTPReadHeaderTimeout, TemplateFlagHTTPReadHeaderTimeout, DefaultHTTPReadHeaderTimeout, "%s HTTP read header timeout").
		WithTemplated(TemplateKeyHTTPWriteTimeout, TemplateFlagHTTPWriteTimeout, DefaultHTTPWriteTimeout, "%s HTTP write timeout").
		WithTemplated(TemplateKeyHTTPIdleTimeout, TemplateFlagHTTPIdleTimeout, DefaultHTTPIdleTimeout, "%s HTTP idle timeout").
		WithTemplated(TemplateKeyHTTPSecure, TemplateFlagHTTPSecure, DefaultHTTPSecure, "%s HTTP secure mode").
		WithTemplated(TemplateKeyHTTPMaxRequestBodySize, TemplateFlagHTTPMaxRequestBodySize, DefaultHTTPMaxRequestBodySize, "%s HTTP max request body size").
		WithTemplated(TemplateKeyHTTPMaxHeaderBytes, TemplateFlagHTTPMaxHeaderBytes, DefaultHTTPMaxHeaderBytes, "%s HTTP max header bytes").
		WithTemplated(TemplateKeyHTTPShutdownTimeout, TemplateFlagHTTPShutdownTimeout, DefaultHTTPShutdownTimeout, "%s HTTP shutdown timeout").
		WithTemplated(TemplateKeyHTTPStrict, TemplateFlagHTTPStrict, DefaultHTTPStrict, "%s HTTP strict mode").
		WithSubBuilder(DefaultCORSSettingsBuilder("cors", ""))
}

// FullHTTPSettingsBuilder HTTP all settings SettingsBuilder
func FullHTTPSettingsBuilder(keyPrefix string, flagPrefix string) *config.SettingsBuilder {
	return DefaultHTTPSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeyHTTPPrivateKeyPath, TemplateFlagHTTPPrivateKeyPath, "", "%s HTTP private key path").
		WithTemplated(TemplateKeyHTTPCertificatePath, TemplateFlagHTTPCertificatePath, "", "%s HTTP certificate path")
}
