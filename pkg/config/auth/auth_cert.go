package auth

import (
	"os"
	"strings"

	"github.com/ElfAstAhe/go-service-template/pkg/config"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
)

// CLI-флаги подсистемы клиентской TLS-аутентификации (mTLS / Cert Auth).
//
//nolint:gosec // G101 : это флаги (параметры)
const (
	TemplateFlagCertEnabled string = "%s-cert"    // CLI-флаг включения аутентификации по клиентским сертификатам
	TemplateFlagCertCAPath  string = "%s-ca-path" // CLI-флаг пути к корневому CA-сертификату проверки клиентов

	//TemplateFlagAuthCertAllowedCNs string = "%s-auth-cert-allowed-cns" // CLI-флаг списка разрешённых Common Name (CN)

	TemplateFlagCertRequired string = "%s-auth-cert-required" // CLI-флаг обязательности предъявления сертификата на уровне TLS
)

// Строковые ключи Viper-маппинга для иерархического связывания параметров mTLS.
//
//nolint:gosec // G101 : это ключи
const (
	TemplateKeyCertEnabled string = "%s.enabled"
	TemplateKeyCertCAPath  string = "%s.ca_path"

	//TemplateKeyAuthCertAllowedCNs string = "%s.allowed_cns"

	TemplateKeyCertRequired string = "%s.required"
)

// Значения по умолчанию для клиентской TLS-аутентификации.
const (
	DefaultCertEnabled  bool = false
	DefaultCertRequired bool = false
)

// CertConfig инкапсулирует параметры проверки клиентских X.509-сертификатов (mTLS)
// для подсистемы безопасности (IAM/Auth).
type CertConfig struct {
	// Enabled признак использования аутентификации по клиентским сертификатам
	Enabled bool `mapstructure:"enabled" json:"enabled,omitempty" yaml:"enabled,omitempty" toml:"enabled,omitempty"`

	// CAPath путь в файловой системе к корневому сертификату CA для верификации цепочки доверия клиента
	CAPath string `mapstructure:"ca_path" json:"ca_path,omitempty" yaml:"ca_path,omitempty" toml:"ca_path,omitempty"`

	//// AllowedCNs белый список разрешённых Common Name (CN) субъектов сертификата (если пуст — разрешены все валидные от CA)
	//AllowedCNs []string `mapstructure:"allowed_cns" json:"allowed_cns,omitempty" yaml:"allowed_cns,omitempty" toml:"allowed_cns,omitempty"`

	// Required определяет строгий режим TLS (RequireAndVerifyClientCert при true, VerifyClientCertIfGiven при false)
	Required bool `mapstructure:"required" json:"required,omitempty" yaml:"required,omitempty" toml:"required,omitempty"`
}

// NewCertConfig — фабричный конструктор конфигурации клиентской TLS-аутентификации.
func NewCertConfig(
	enabled bool,
	caPath string,
	//allowedCNs []string,
	required bool,
) *CertConfig {
	return &CertConfig{
		Enabled: enabled,
		CAPath:  caPath,
		//AllowedCNs: allowedCNs,
		Required: required,
	}
}

// NewDefaultCertConfig собирает конфигурацию mTLS по умолчанию.
func NewDefaultCertConfig() *CertConfig {
	return NewCertConfig(
		DefaultCertEnabled,
		"",
		//nil,
		DefaultCertRequired,
	)
}

// Validate осуществляет семантическую и системную проверку путей к CA-сертификату на этапе запуска (Fail-Fast).
func (acc *CertConfig) Validate() error {
	if !acc.Enabled {
		return nil
	}
	if strings.TrimSpace(acc.CAPath) == "" {
		return errs.NewConfigValidateError("cert auth", "CAPath", "is required", nil)
	}
	if _, err := os.Stat(acc.CAPath); err != nil {
		if os.IsNotExist(err) {
			return errs.NewConfigValidateError("cert auth", "CAPath", "does not exist", err)
		}

		return errs.NewConfigValidateError("cert auth", "CAPath", "path check failed", err)
	}

	return nil
}

// DefaultCertSettingsBuilder Auth Cert settings with defaults SettingsBuilder
func DefaultCertSettingsBuilder(keyPrefix, flagPrefix string) *config.SettingsBuilder {
	return config.NewSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeyCertEnabled, TemplateFlagCertEnabled, DefaultCertEnabled, "%s use cert auth").
		WithTemplated(TemplateKeyCertRequired, TemplateFlagCertRequired, DefaultCertRequired, "%s require client certificate")
}

// FullCertSettingsBuilder Auth Cert all settings SettingsBuilder
func FullCertSettingsBuilder(keyPrefix, flagPrefix string) *config.SettingsBuilder {
	return DefaultCertSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeyCertCAPath, TemplateFlagCertCAPath, "", "%s CA cert path")
}
