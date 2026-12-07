package auth

import (
	"github.com/ElfAstAhe/go-service-template/pkg/config"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// Config объединяет настройки всех поддерживаемых механизмов аутентификации сервиса
// (Basic Auth, JWT, клиентские TLS-сертификаты mTLS).
type Config struct {
	// Basic конфигурация HTTP/gRPC Basic-аутентификации
	Basic *BasicConfig `mapstructure:"basic" json:"basic,omitempty" yaml:"basic,omitempty" toml:"basic,omitempty"`

	// JWT конфигурация выпуска и проверки JWT-токенов
	JWT *JWTConfig `mapstructure:"jwt" json:"jwt,omitempty" yaml:"jwt,omitempty" toml:"jwt,omitempty"`

	// Cert конфигурация клиентской TLS-аутентификации (mTLS)
	Cert *CertConfig `mapstructure:"cert" json:"cert,omitempty" yaml:"cert,omitempty" toml:"cert,omitempty"`
}

// NewConfig — фабричный конструктор корневой конфигурации подсистемы аутентификации.
func NewConfig(
	basic *BasicConfig,
	jwt *JWTConfig,
	cert *CertConfig,
) *Config {
	return &Config{
		Basic: basic,
		JWT:   jwt,
		Cert:  cert,
	}
}

// NewDefaultConfig собирает конфигурацию подсистемы аутентификации со значениями по умолчанию
// для всех поддерживаемых провайдеров.
func NewDefaultConfig() *Config {
	return NewConfig(
		NewDefaultBasicConfig(),
		NewDefaultJWTConfig(),
		NewDefaultCertConfig(),
	)
}

// Validate осуществляет каскадную проверку всех инициализированных конфигураций провайдеров
// аутентификации на этапе запуска приложения (Fail-Fast).
func (c *Config) Validate() error {
	if !utils.IsNil(c.Basic) {
		if err := c.Basic.Validate(); err != nil {
			return errs.NewConfigValidateError("auth", "basic", "validation failed", err)
		}
	}
	if !utils.IsNil(c.JWT) {
		if err := c.JWT.Validate(); err != nil {
			return errs.NewConfigValidateError("auth", "jwt", "validation failed", err)
		}
	}
	if !utils.IsNil(c.Cert) {
		if err := c.Cert.Validate(); err != nil {
			return errs.NewConfigValidateError("auth", "cert", "validation failed", err)
		}
	}

	return nil
}

// BuildBasicPrefixes конструирует key и flag префиксы basic auth
func BuildBasicPrefixes(keyPrefix, flagPrefix string) (string, string) {
	return keyPrefix + ".basic", "basic"
}

// BuildJWTPrefixes конструирует key и flag префиксы JWT auth
func BuildJWTPrefixes(keyPrefix, flagPrefix string) (string, string) {
	return keyPrefix + ".jwt", "jwt"
}

// BuildCertPrefixes конструирует key и flag префиксы cert auth
func BuildCertPrefixes(keyPrefix, flagPrefix string) (string, string) {
	return keyPrefix + ".cert", "cert"
}

// DefaultConfigSettingsBuilder auth settings with defaults SettingsBuilder
func DefaultConfigSettingsBuilder(keyPrefix, flagPrefix string) *config.SettingsBuilder {
	return config.NewSettingsBuilder(keyPrefix, flagPrefix).
		WithSubBuilder(DefaultBasicSettingsBuilder("basic", "")).
		WithSubBuilder(DefaultCertSettingsBuilder("cert", "")).
		WithSubBuilder(DefaultJWTSettingsBuilder("jwt", ""))
}

// FullConfigSettingsBuilder auth all settings SettingsBuilder
func FullConfigSettingsBuilder(keyPrefix, flagPrefix string) *config.SettingsBuilder {
	return config.NewSettingsBuilder(keyPrefix, flagPrefix).
		WithSubBuilder(FullBasicSettingsBuilder("basic", "")).
		WithSubBuilder(FullCertSettingsBuilder("cert", "")).
		WithSubBuilder(FullJWTSettingsBuilder("jwt", ""))
}
