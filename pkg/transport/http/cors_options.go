package http

import (
	"fmt"
	"net/http"
	"slices"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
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
		HeaderAccept,
		HeaderAuthorization,
		HeaderContentType,
		HeaderXRequestID,
	}

	// DefaultCORSExposedHeaders задаёт список заголовков ответа, доступных клиентскому скрипту, по умолчанию.
	DefaultCORSExposedHeaders = []string{
		HeaderXRequestID,
	}
)

// CORSOption определяет функциональную опцию настройки [CORSOptions].
type CORSOption func(*CORSOptions)

// CORSOptions описывает параметры политики совместного использования ресурсов между источниками (CORS)
// для HTTP-роутера.
type CORSOptions struct {
	Enabled          bool
	AllowedOrigins   []string
	AllowedMethods   []string
	AllowedHeaders   []string
	ExposedHeaders   []string
	AllowCredentials bool
	MaxAge           int
}

// NewCORSOptions возвращает экземпляр [CORSOptions] со значениями по умолчанию.
// По умолчанию CORS отключен (Enabled: false).
func NewCORSOptions() *CORSOptions {
	return &CORSOptions{
		Enabled:          DefaultCORSEnabled,
		AllowedOrigins:   slices.Clone(DefaultCORSAllowedOrigins),
		AllowedMethods:   slices.Clone(DefaultCORSAllowedMethods),
		AllowedHeaders:   slices.Clone(DefaultCORSAllowedHeaders),
		ExposedHeaders:   slices.Clone(DefaultCORSExposedHeaders),
		AllowCredentials: DefaultCORSAllowCredentials,
		MaxAge:           DefaultCORSMaxAge,
	}
}

// Validate проверяет согласованность параметров CORS.
//
// Возвращает [*errs.InvalidArgumentError], если структура равна nil либо при включённом CORS
// не задан ни один источник, используется wildcard "*" совместно с AllowCredentials == true
// или указан отрицательный MaxAge.
func (co *CORSOptions) Validate() error {
	if utils.IsNil(co) {
		return errs.NewInvalidArgumentError("corsOptions", "is nil")
	}
	if !co.Enabled {
		return nil
	}
	if len(co.AllowedOrigins) == 0 {
		return errs.NewInvalidArgumentError("allowedOrigins", "at least one allowed origin is required when CORS is enabled")
	}
	if co.AllowCredentials && slices.Contains(co.AllowedOrigins, "*") {
		return errs.NewInvalidArgumentError("allowCredentials", "wildcard origin '*' cannot be combined with allowCredentials=true")
	}
	if co.MaxAge < 0 {
		return errs.NewInvalidArgumentError("maxAge", fmt.Sprintf("must be >= 0, got %d", co.MaxAge))
	}

	return nil
}

// WithCORSEnabled включает или отключает обработку CORS.
func WithCORSEnabled(enabled bool) CORSOption {
	return func(o *CORSOptions) {
		if !utils.IsNil(o) {
			o.Enabled = enabled
		}
	}
}

// WithCORSAllowCredentials разрешает или запрещает передачу учётных данных (cookies, Authorization) в CORS-запросах.
func WithCORSAllowCredentials(allow bool) CORSOption {
	return func(o *CORSOptions) {
		if !utils.IsNil(o) {
			o.AllowCredentials = allow
		}
	}
}

// WithCORSMaxAge задаёт время кэширования результатов preflight-запросов (в секундах).
func WithCORSMaxAge(maxAge int) CORSOption {
	return func(o *CORSOptions) {
		if !utils.IsNil(o) {
			o.MaxAge = maxAge
		}
	}
}

// WithCORSAllowedOrigins задаёт список разрешённых источников (Origin).
func WithCORSAllowedOrigins(origins ...string) CORSOption {
	return func(o *CORSOptions) {
		if !utils.IsNil(o) {
			o.AllowedOrigins = origins
		}
	}
}

// WithCORSAllowedMethods задаёт список разрешённых HTTP-методов.
func WithCORSAllowedMethods(methods ...string) CORSOption {
	return func(o *CORSOptions) {
		if !utils.IsNil(o) {
			o.AllowedMethods = methods
		}
	}
}

// WithCORSAllowedHeaders задаёт список разрешённых заголовков входящего запроса.
func WithCORSAllowedHeaders(headers ...string) CORSOption {
	return func(o *CORSOptions) {
		if !utils.IsNil(o) {
			o.AllowedHeaders = headers
		}
	}
}

// WithCORSExposedHeaders задаёт список заголовков ответа, доступных клиентскому скрипту.
func WithCORSExposedHeaders(headers ...string) CORSOption {
	return func(o *CORSOptions) {
		if !utils.IsNil(o) {
			o.ExposedHeaders = headers
		}
	}
}
