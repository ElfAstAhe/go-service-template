package transport

import (
	"fmt"
	"net/http"
	"slices"

	pkgconf "github.com/ElfAstAhe/go-service-template/pkg/config"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	pkghttp "github.com/ElfAstAhe/go-service-template/pkg/transport/http"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// Шаблоны имён CLI-флагов для настройки политики CORS.
//
//nolint:gosec // G101 : это флаги
const (
	TemplateFlagCORSEnabled          string = "%s-cors"
	TemplateFlagCORSAllowedOrigins   string = "%s-allowed-origins"
	TemplateFlagCORSAllowedMethods   string = "%s-allowed-methods"
	TemplateFlagCORSAllowedHeaders   string = "%s-allowed-headers"
	TemplateFlagCORSExposedHeaders   string = "%s-exposed-headers"
	TemplateFlagCORSAllowCredentials string = "%s-cors-allow-credentials"
	TemplateFlagCORSMaxAge           string = "%s-cors-max-age"
)

// Шаблоны ключей конфигурационного файла (mapstructure / viper) для настройки политики CORS.
//
//nolint:gosec // G101 : это ключи
const (
	TemplateKeyCORSEnabled          string = "%s.enabled"
	TemplateKeyCORSAllowedOrigins   string = "%s.allowed_origins"
	TemplateKeyCORSAllowedMethods   string = "%s.allowed_methods"
	TemplateKeyCORSAllowedHeaders   string = "%s.allowed_headers"
	TemplateKeyCORSExposedHeaders   string = "%s.exposed_headers"
	TemplateKeyCORSAllowCredentials string = "%s.allow_credentials"
	TemplateKeyCORSMaxAge           string = "%s.max_age"
)

// Значения скалярных параметров CORS по умолчанию.
const (
	DefaultCORSEnabled          bool = false
	DefaultCORSAllowCredentials bool = false
	DefaultCORSMaxAge           int  = 300
)

// Значения списочных параметров CORS по умолчанию.
var (
	// DefaultCORSAllowedOrigins задаёт список разрешённых источников (Origin) по умолчанию.
	DefaultCORSAllowedOrigins = []string{"*"}

	// DefaultCORSAllowedMethods задаёт список разрешённых HTTP-методов по умолчанию.
	DefaultCORSAllowedMethods = []string{
		http.MethodGet,
		http.MethodPost,
		http.MethodPut,
		http.MethodPatch,
		http.MethodDelete,
		http.MethodOptions,
	}

	// DefaultCORSAllowedHeaders задаёт список разрешённых заголовков запроса по умолчанию.
	DefaultCORSAllowedHeaders = []string{
		pkghttp.HeaderAccept,
		pkghttp.HeaderAuthorization,
		pkghttp.HeaderContentType,
		pkghttp.HeaderXRequestID,
	}

	// DefaultCORSExposedHeaders задаёт список заголовков ответа, доступных клиентскому скрипту, по умолчанию.
	DefaultCORSExposedHeaders = []string{
		pkghttp.HeaderXRequestID,
	}
)

// CORSConfig описывает настройки политики совместного использования ресурсов между источниками (CORS).
type CORSConfig struct {
	Enabled          bool     `mapstructure:"enabled" json:"enabled,omitempty" yaml:"enabled,omitempty" toml:"enabled,omitempty"`
	AllowedOrigins   []string `mapstructure:"allowed_origins" json:"allowed_origins,omitempty" yaml:"allowed_origins,omitempty" toml:"allowed_origins,omitempty"`
	AllowedMethods   []string `mapstructure:"allowed_methods" json:"allowed_methods,omitempty" yaml:"allowed_methods,omitempty" toml:"allowed_methods,omitempty"`
	AllowedHeaders   []string `mapstructure:"allowed_headers" json:"allowed_headers,omitempty" yaml:"allowed_headers,omitempty" toml:"allowed_headers,omitempty"`
	ExposedHeaders   []string `mapstructure:"exposed_headers" json:"exposed_headers,omitempty" yaml:"exposed_headers,omitempty" toml:"exposed_headers,omitempty"`
	AllowCredentials bool     `mapstructure:"allow_credentials" json:"allow_credentials,omitempty" yaml:"allow_credentials,omitempty" toml:"allow_credentials,omitempty"`
	MaxAge           int      `mapstructure:"max_age" json:"max_age,omitempty" yaml:"max_age,omitempty" toml:"max_age,omitempty"`
}

var _ pkgconf.Validator = (*CORSConfig)(nil)

// NewDefaultCORSConfig возвращает конфигурацию CORS со значениями по умолчанию.
// По умолчанию CORS отключен (Enabled: false).
func NewDefaultCORSConfig() *CORSConfig {
	return &CORSConfig{
		Enabled:          DefaultCORSEnabled,
		AllowedOrigins:   slices.Clone(DefaultCORSAllowedOrigins),
		AllowedMethods:   slices.Clone(DefaultCORSAllowedMethods),
		AllowedHeaders:   slices.Clone(DefaultCORSAllowedHeaders),
		ExposedHeaders:   slices.Clone(DefaultCORSExposedHeaders),
		AllowCredentials: DefaultCORSAllowCredentials,
		MaxAge:           DefaultCORSMaxAge,
	}
}

// Validate проверяет согласованность параметров CORS-конфигурации.
//
// Возвращает [*errs.ConfigValidateError], если конфигурация равна nil либо при включённом CORS
// не задан ни один источник, используется wildcard "*" совместно с AllowCredentials == true
// или указан отрицательный MaxAge.
func (cc *CORSConfig) Validate() error {
	if utils.IsNil(cc) {
		return errs.NewConfigValidateError("cors", "cors", "config is nil", nil)
	}
	if !cc.Enabled {
		return nil
	}
	if len(cc.AllowedOrigins) == 0 {
		return errs.NewConfigValidateError("cors", "allowed_origins", "at least one allowed origin is required when CORS is enabled", nil)
	}
	if cc.AllowCredentials && slices.Contains(cc.AllowedOrigins, "*") {
		return errs.NewConfigValidateError("cors", "allow_credentials", "wildcard origin '*' cannot be combined with allow_credentials=true", nil)
	}
	if cc.MaxAge < 0 {
		return errs.NewConfigValidateError("cors", "max_age", fmt.Sprintf("must be >= 0, got %d", cc.MaxAge), nil)
	}

	return nil
}

// DefaultCORSSettingsBuilder регистрирует базовый набор ключей и CLI-флагов CORS в [pkgconf.SettingsBuilder].
func DefaultCORSSettingsBuilder(keyPrefix, flagPrefix string) *pkgconf.SettingsBuilder {
	return pkgconf.NewSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeyCORSEnabled, TemplateFlagCORSEnabled, DefaultCORSEnabled, "%s CORS enabled").
		WithTemplated(TemplateKeyCORSAllowedOrigins, TemplateFlagCORSAllowedOrigins, DefaultCORSAllowedOrigins, `%s CORS allowed origins comma separated, like: "origin1,origin2,originN"`).
		WithTemplated(TemplateKeyCORSAllowedMethods, TemplateFlagCORSAllowedMethods, DefaultCORSAllowedMethods, `%s CORS allowed methods comma separated, like: "meth1,meth2,methN"`).
		WithTemplated(TemplateKeyCORSAllowedHeaders, TemplateFlagCORSAllowedHeaders, DefaultCORSAllowedHeaders, `%s CORS allowed headers comma separated, like: "header1,header2,headerN"`).
		WithTemplated(TemplateKeyCORSExposedHeaders, TemplateFlagCORSExposedHeaders, DefaultCORSExposedHeaders, `%s CORS exposed headers comma separated, like: "header1,header2,headerN"`).
		WithTemplated(TemplateKeyCORSAllowCredentials, TemplateFlagCORSAllowCredentials, DefaultCORSAllowCredentials, "%s CORS allow credentials").
		WithTemplated(TemplateKeyCORSMaxAge, TemplateFlagCORSMaxAge, DefaultCORSMaxAge, "%s CORS max age")
}

// FullCORSSettingsBuilder регистрирует полный набор ключей и CLI-флагов CORS в [pkgconf.SettingsBuilder].
func FullCORSSettingsBuilder(keyPrefix, flagPrefix string) *pkgconf.SettingsBuilder {
	return DefaultCORSSettingsBuilder(keyPrefix, flagPrefix)
}
