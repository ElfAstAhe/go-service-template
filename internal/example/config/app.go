package config

import (
	pkgconf "github.com/ElfAstAhe/go-service-template/pkg/config"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	pkgextconf "github.com/ElfAstAhe/go-service-template/pkg/ext/config"
)

// Значения по умолчанию для прикладных параметров приложения.
const (
	defaultAppNodeName string = "example-service"
)

// AppConfig определяет конфигурацию приложения, расширяя базовый [pkgconf.AppConfig].
type AppConfig struct {
	*pkgextconf.AppConfig `mapstructure:",squash"`
}

var _ pkgconf.Validator = (*AppConfig)(nil)

// NewAppConfig создаёт экземпляр [AppConfig] с явно заданными параметрами.
func NewAppConfig(
	base *pkgextconf.AppConfig,
) *AppConfig {
	return &AppConfig{
		AppConfig: base,
	}
}

// NewDefaultAppConfig создаёт экземпляр [AppConfig], заполненный значениями по умолчанию.
func NewDefaultAppConfig() *AppConfig {
	return NewAppConfig(
		pkgextconf.NewDefaultAppConfig(
			pkgconf.DefaultAppEnv,
			defaultAppNodeName,
		),
	)
}

// Validate проверяет корректность базовых и прикладных параметров конфигурации приложения.
func (ac *AppConfig) Validate() error {
	if err := ac.AppConfig.Validate(); err != nil {
		return errs.NewConfigValidateError("app", "base", "validation failed", err)
	}

	return nil
}

func appSettingsBuilder(keyPrefix, flagPrefix string) *pkgconf.SettingsBuilder {
	return pkgextconf.DefaultAppSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(pkgextconf.TemplateKeyAppNodeName, pkgextconf.TemplateFlagAppNodeName, defaultAppNodeName, "%s node name").
		WithTemplated(pkgextconf.TemplateKeyAppAcceptTokenIssuers, pkgextconf.TemplateFlagAppAcceptTokenIssuers, []string{}, `%s accept token issuers separated by comma, like: "issuer1,issuer2,issuer3"`)
}
