package config

import (
	"strings"

	pkgconf "github.com/ElfAstAhe/go-service-template/pkg/config"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
)

// Шаблоны CLI-флагов для расширенных параметров приложения (подставляется префикс флагов).
//
//nolint:gosec // G101 : app params
const (
	TemplateFlagAppNodeName           string = "%s-node-name"
	TemplateFlagAppMaxListLimit       string = "%s-max-list-limit"
	TemplateFlagAppCipherKey          string = "%s-cipher-key"
	TemplateFlagAppAcceptTokenIssuers string = "%s-accept-token-issuers"
)

// Шаблоны ключей конфигурации (YAML/JSON/TOML/ENV) для расширенных параметров приложения.
//
//nolint:gosec // G101 : app params
const (
	TemplateKeyAppNodeName           string = "%s.node_name"
	TemplateKeyAppMaxListLimit       string = "%s.max_list_limit"
	TemplateKeyAppCipherKey          string = "%s.cipher_key"
	TemplateKeyAppAcceptTokenIssuers string = "%s.accept_token_issuers"
)

// Значения по умолчанию для расширенных параметров приложения.
//
//nolint:gosec // G101 : dev/test default conf vals
const (
	DefaultAppMaxListLimit int    = 100
	DefaultAppCipherKey    string = "123456"
)

// AppConfig расширяет базовую конфигурацию фреймворка [pkgconf.AppConfig], инкапсулируя
// метаданные узла, лимиты выборок, параметры криптографии и список доверенных издателей токенов безопасности.
type AppConfig struct {
	*pkgconf.AppConfig `mapstructure:",squash"`

	// NodeName задаёт уникальное наименование узла сервиса в кластере (например, "some-service-123").
	NodeName string `mapstructure:"node_name" json:"node_name,omitempty" yaml:"node_name,omitempty" toml:"node_name,omitempty"`
	// MaxListLimit задаёт максимальный размер выборки по умолчанию для списочных запросов.
	MaxListLimit int `mapstructure:"max_list_limit" json:"max_list_limit,omitempty" yaml:"max_list_limit,omitempty" toml:"max_list_limit,omitempty"`
	// AcceptTokenIssuers содержит перечень доверенных издателей (iss) токенов безопасности.
	AcceptTokenIssuers []string `mapstructure:"accept_token_issuers" json:"accept_token_issuers,omitempty" yaml:"accept_token_issuers,omitempty" toml:"accept_token_issuers,omitempty"`
	// CipherKey задаёт секретный ключ симметричного шифрования чувствительных данных приложения.
	CipherKey string `mapstructure:"cipher_key" json:"cipher_key,omitempty" yaml:"cipher_key,omitempty" toml:"cipher_key,omitempty"`
}

// NewAppConfig создаёт экземпляр [AppConfig] с явно заданными базовыми и расширенными параметрами.
func NewAppConfig(
	base *pkgconf.AppConfig,
	nodeName string,
	maxListLimit int,
	acceptTokenIssuers []string,
	cipherKey string,
) *AppConfig {
	return &AppConfig{
		AppConfig:          base,
		NodeName:           nodeName,
		MaxListLimit:       maxListLimit,
		AcceptTokenIssuers: acceptTokenIssuers,
		CipherKey:          cipherKey,
	}
}

// NewDefaultAppConfig создаёт экземпляр [AppConfig] для указанного окружения env и имени узла nodeName,
// заполненный значениями по умолчанию ([DefaultAppMaxListLimit], [DefaultAppCipherKey]).
func NewDefaultAppConfig(
	env string,
	nodeName string,
) *AppConfig {
	return NewAppConfig(
		pkgconf.NewDefaultAppConfig(env),
		nodeName,
		DefaultAppMaxListLimit,
		[]string{},
		DefaultAppCipherKey,
	)
}

// Validate проверяет корректность базовых и расширенных параметров конфигурации приложения.
//
// Возвращает ошибку валидации конфигурации, если базовые настройки некорректны,
// не заданы обязательные поля (NodeName, CipherKey, AcceptTokenIssuers) или MaxListLimit <= 0.
//
//goland:noinspection DuplicatedCode
func (ac *AppConfig) Validate() error {
	if ac == nil {
		return errs.NewConfigValidateError("app", "", "config is nil", nil)
	}
	if ac.AppConfig == nil {
		return errs.NewConfigValidateError("app", "base", "base config is nil", nil)
	}
	if err := ac.AppConfig.Validate(); err != nil {
		return errs.NewConfigValidateError("app", "base", "validation failed", err)
	}
	if strings.TrimSpace(ac.NodeName) == "" {
		return errs.NewConfigValidateError("app", "node_name", "is required", nil)
	}
	if ac.MaxListLimit <= 0 {
		return errs.NewConfigValidateError("app", "max_list_limit", "must be greater than 0", nil)
	}
	if strings.TrimSpace(ac.CipherKey) == "" {
		return errs.NewConfigValidateError("app", "cipher_key", "must not be empty", nil)
	}
	if len(ac.AcceptTokenIssuers) == 0 {
		return errs.NewConfigValidateError("app", "accept_token_issuers", "must not be empty", nil)
	}

	return nil
}

// DefaultAppSettingsBuilder расширяет базовый построитель настроек [pkgconf.DefaultAppSettingsBuilder]
// опциональными параметрами приложения (max_list_limit, cipher_key), имеющими значения по умолчанию.
func DefaultAppSettingsBuilder(keyPrefix, flagPrefix string) *pkgconf.SettingsBuilder {
	return pkgconf.DefaultAppSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeyAppMaxListLimit, TemplateFlagAppMaxListLimit, DefaultAppMaxListLimit, "%s max list limit").
		WithTemplated(TemplateKeyAppCipherKey, TemplateFlagAppCipherKey, DefaultAppCipherKey, "%s cipher key")
}

// FullAppSettingsBuilder расширяет [DefaultAppSettingsBuilder] обязательными параметрами приложения
// (node_name, accept_token_issuers) для полной регистрации CLI-флагов и ключей конфигурации.
func FullAppSettingsBuilder(keyPrefix, flagPrefix string) *pkgconf.SettingsBuilder {
	return DefaultAppSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeyAppNodeName, TemplateFlagAppNodeName, "", "%s node name").
		WithTemplated(TemplateKeyAppAcceptTokenIssuers, TemplateFlagAppAcceptTokenIssuers, []string{}, `%s accept token issuers separated by comma, like: "issuer1,issuer2,issuer3"`)
}
