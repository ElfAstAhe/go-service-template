package config

import (
	"strings"

	pkgconf "github.com/ElfAstAhe/go-service-template/pkg/config"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
)

// Шаблоны CLI-флагов для прикладных параметров приложения.
const (
	templateFlagAppNodeName     string = "%s-node-name"
	templateFlagAppMaxListLimit string = "%s-max-list-limit"
)

// Шаблоны ключей конфигурации для прикладных параметров приложения.
const (
	templateKeyAppNodeName     string = "%s.node_name"
	templateKeyAppMaxListLimit string = "%s.max_list_limit"
)

// Значения по умолчанию для прикладных параметров приложения.
const (
	defaultAppNodeName     string = "example-service"
	defaultAppMaxListLimit int    = 100
)

// AppConfig определяет конфигурацию приложения, расширяя базовый [pkgconf.AppConfig].
type AppConfig struct {
	*pkgconf.AppConfig `mapstructure:",squash"`
	// NodeName задаёт уникальное имя инстанса (ноды) сервиса в кластере.
	NodeName string `mapstructure:"node_name" json:"node_name,omitempty" yaml:"node_name,omitempty" toml:"node_name,omitempty"`
	// MaxListLimit задаёт максимально допустимый размер выборки (лимит элементов) для списочных запросов.
	MaxListLimit int `mapstructure:"max_list_limit" json:"max_list_limit,omitempty" yaml:"max_list_limit,omitempty" toml:"max_list_limit,omitempty"`
}

var _ pkgconf.Validator = (*AppConfig)(nil)

// NewAppConfig создаёт экземпляр [AppConfig] с явно заданными параметрами.
func NewAppConfig(
	base *pkgconf.AppConfig,
	nodeName string,
	maxListLimit int,
) *AppConfig {
	return &AppConfig{
		AppConfig:    base,
		NodeName:     nodeName,
		MaxListLimit: maxListLimit,
	}
}

// NewDefaultAppConfig создаёт экземпляр [AppConfig], заполненный значениями по умолчанию.
func NewDefaultAppConfig() *AppConfig {
	return NewAppConfig(
		pkgconf.NewDefaultAppConfig(
			pkgconf.DefaultAppEnv,
		),
		defaultAppNodeName,
		defaultAppMaxListLimit,
	)
}

// Validate проверяет корректность базовых и прикладных параметров конфигурации приложения.
func (ac *AppConfig) Validate() error {
	if err := ac.AppConfig.Validate(); err != nil {
		return errs.NewConfigValidateError("app", "base", "validation failed", err)
	}
	if strings.TrimSpace(ac.NodeName) == "" {
		return errs.NewConfigValidateError("app", "node_name", "is required", nil)
	}
	if ac.MaxListLimit <= 0 {
		return errs.NewConfigValidateError("app", "max_list_limit", "must be greater than 0", nil)
	}

	return nil
}

func appSettingsBuilder(keyPrefix, flagPrefix string) *pkgconf.SettingsBuilder {
	return pkgconf.FullAppSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(templateKeyAppNodeName, templateFlagAppNodeName, defaultAppNodeName, "%s app node name").
		WithTemplated(templateKeyAppMaxListLimit, templateFlagAppMaxListLimit, defaultAppMaxListLimit, "%s app max list limit")
}
