package transport

import (
	"fmt"
	"net/http"
	"slices"

	pkgconf "github.com/ElfAstAhe/go-service-template/pkg/config"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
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
		Enabled:          false,
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-Request-ID"},
		ExposedHeaders:   []string{"X-Request-ID"},
		AllowCredentials: false,
		MaxAge:           300,
	}
}

// Validate проверяет согласованность параметров CORS-конфигурации.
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
