package auth

import (
	"strings"

	"github.com/ElfAstAhe/go-service-template/pkg/config"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
)

// CLI-флаги подсистемы Basic-аутентификации.
//
//nolint:gosec // G101 : это флаги (параметры)
const (
	TemplateFlagBasicEnabled string = "%s-basic" // CLI-флаг включения Basic-аутентификации
	TemplateFlagBasicRealm   string = "%s-realm" // CLI-флаг наименования защищаемой зоны (Realm)
)

// Строковые ключи Viper-маппинга для иерархического связывания параметров Basic Auth.
//
//nolint:gosec // G101 : это ключи конфигурации
const (
	TemplateKeyBasicEnabled string = "%s.enabled"
	TemplateKeyBasicRealm   string = "%s.realm"
)

// Значения по умолчанию для Basic-аутентификации.
const (
	DefaultBasicEnabled bool   = false
	DefaultBasicRealm   string = "Restricted"
)

// BasicConfig инкапсулирует параметры HTTP/gRPC Basic-аутентификации
// для подсистемы безопасности (IAM/Auth).
type BasicConfig struct {
	// Enabled признак использования Basic-аутентификации
	Enabled bool `mapstructure:"enabled" json:"enabled,omitempty" yaml:"enabled,omitempty" toml:"enabled,omitempty"`

	// Realm строковый идентификатор защищаемой области безопасности (заголовок WWW-Authenticate)
	Realm string `mapstructure:"realm" json:"realm,omitempty" yaml:"realm,omitempty" toml:"realm,omitempty"`
}

// NewBasicConfig — фабричный конструктор конфигурации Basic-аутентификации.
func NewBasicConfig(
	enabled bool,
	realm string,
	// users map[string]string,
) *BasicConfig {
	return &BasicConfig{
		Enabled: enabled,
		Realm:   realm,
	}
}

// NewDefaultBasicConfig собирает конфигурацию Basic-аутентификации по умолчанию.
func NewDefaultBasicConfig() *BasicConfig {
	return NewBasicConfig(
		DefaultBasicEnabled,
		DefaultBasicRealm,
	)
}

// Validate осуществляет семантическую проверку параметров Basic-аутентификации на этапе запуска (Fail-Fast).
func (abc *BasicConfig) Validate() error {
	if !abc.Enabled {
		return nil
	}
	if strings.TrimSpace(abc.Realm) == "" {
		return errs.NewConfigValidateError("basic auth", "realm", "is required", nil)
	}

	return nil
}

// DefaultBasicSettingsBuilder Auth Basic settings with defaults SettingsBuilder
func DefaultBasicSettingsBuilder(keyPrefix, flagPrefix string) *config.SettingsBuilder {
	return config.NewSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeyBasicEnabled, TemplateFlagBasicEnabled, DefaultBasicEnabled, "%s use basic auth").
		WithTemplated(TemplateKeyBasicRealm, TemplateFlagBasicRealm, DefaultBasicRealm, "%s basic auth realm")
}

// FullBasicSettingsBuilder auth basic all settings SettingsBuilder (for backward compatibility)
func FullBasicSettingsBuilder(keyPrefix, flagPrefix string) *config.SettingsBuilder {
	return DefaultBasicSettingsBuilder(keyPrefix, flagPrefix)
}
