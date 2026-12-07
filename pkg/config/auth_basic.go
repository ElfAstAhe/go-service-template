package config

import (
	"strings"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
)

// CLI-флаги подсистемы Basic-аутентификации.
//
//nolint:gosec // G101 : это флаги (параметры)
const (
	TemplateFlagAuthBasicEnabled string = "%s-basic" // CLI-флаг включения Basic-аутентификации
	TemplateFlagAuthBasicRealm   string = "%s-realm" // CLI-флаг наименования защищаемой зоны (Realm)
)

// Строковые ключи Viper-маппинга для иерархического связывания параметров Basic Auth.
//
//nolint:gosec // G101 : это ключи конфигурации
const (
	TemplateKeyAuthBasicEnabled string = "%s.enabled"
	TemplateKeyAuthBasicRealm   string = "%s.realm"
)

// Значения по умолчанию для Basic-аутентификации.
const (
	DefaultAuthBasicEnabled bool   = false
	DefaultAuthBasicRealm   string = "Restricted"
)

// AuthBasicConfig инкапсулирует параметры HTTP/gRPC Basic-аутентификации
// для подсистемы безопасности (IAM/Auth).
type AuthBasicConfig struct {
	// Enabled признак использования Basic-аутентификации
	Enabled bool `mapstructure:"enabled" json:"enabled,omitempty" yaml:"enabled,omitempty" toml:"enabled,omitempty"`

	// Realm строковый идентификатор защищаемой области безопасности (заголовок WWW-Authenticate)
	Realm string `mapstructure:"realm" json:"realm,omitempty" yaml:"realm,omitempty" toml:"realm,omitempty"`
}

// NewAuthBasicConfig — фабричный конструктор конфигурации Basic-аутентификации.
func NewAuthBasicConfig(
	enabled bool,
	realm string,
	// users map[string]string,
) *AuthBasicConfig {
	return &AuthBasicConfig{
		Enabled: enabled,
		Realm:   realm,
	}
}

// NewDefaultAuthBasicConfig собирает конфигурацию Basic-аутентификации по умолчанию.
func NewDefaultAuthBasicConfig() *AuthBasicConfig {
	return NewAuthBasicConfig(
		DefaultAuthBasicEnabled,
		DefaultAuthBasicRealm,
	)
}

// Validate осуществляет семантическую проверку параметров Basic-аутентификации на этапе запуска (Fail-Fast).
func (abc *AuthBasicConfig) Validate() error {
	if !abc.Enabled {
		return nil
	}
	if strings.TrimSpace(abc.Realm) == "" {
		return errs.NewConfigValidateError("basic auth", "realm", "is required", nil)
	}

	return nil
}

// DefaultAuthBasicSettingsBuilder Auth Basic settings with defaults SettingsBuilder
func DefaultAuthBasicSettingsBuilder(keyPrefix, flagPrefix string) *SettingsBuilder {
	return NewSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeyAuthBasicEnabled, TemplateFlagAuthBasicEnabled, DefaultAuthBasicEnabled, "%s use basic auth").
		WithTemplated(TemplateKeyAuthBasicRealm, TemplateFlagAuthBasicRealm, DefaultAuthBasicRealm, "%s basic auth realm")
}

// FullAuthBasicSettingsBuilder auth basic all settings SettingsBuilder (for backward compatibility)
func FullAuthBasicSettingsBuilder(keyPrefix, flagPrefix string) *SettingsBuilder {
	return DefaultAuthBasicSettingsBuilder(keyPrefix, flagPrefix)
}
