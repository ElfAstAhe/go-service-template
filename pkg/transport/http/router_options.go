package http

import (
	"net/http"
	"slices"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/transport/http/auth"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// Значения параметров HTTP-роутера по умолчанию.
const (
	// DefaultRouterMaxRequestBodySize max http body size 4Mb default
	DefaultRouterMaxRequestBodySize int = 1024 * 1024 * 4
)

// RouterOptionsHolder обеспечивает доступ к встроенному экземпляру [RouterOptions].
// Любая прикладная структура опций, встроившая *RouterOptions, реализует этот интерфейс автоматически.
type RouterOptionsHolder interface {
	GetOptions() *RouterOptions
	Validate() error
}

// RouterOption определяет строго типизированную функциональную опцию настройки роутера.
type RouterOption[T RouterOptionsHolder] func(T)

// RouterOptions инкапсулирует параметры настройки HTTP-роутера, конвейера middleware,
// аутентификации и встроенных системных эндпоинтов.
type RouterOptions struct {
	MaxRequestBodySize int
	AuthProviders      []*auth.HTTPAuthProvider
	Middlewares        []any
	Mounts             []*MountPoint
	CORS               *CORSOptions
	NonSecurePaths     *PathMatchers
	SecurePaths        *PathMatchers
	SkipAuth           func(*http.Request) bool
}

var _ RouterOptionsHolder = (*RouterOptions)(nil)

// NewRouterOptions возвращает экземпляр [RouterOptions] со значениями по умолчанию.
func NewRouterOptions() *RouterOptions {
	return &RouterOptions{
		MaxRequestBodySize: DefaultRouterMaxRequestBodySize,
		Middlewares:        make([]any, 0),
		Mounts:             make([]*MountPoint, 0),
		CORS:               NewCORSOptions(),
	}
}

// Validate проверяет согласованность параметров HTTP-роутера.
func (ro *RouterOptions) Validate() error {
	if utils.IsNil(ro) {
		return errs.NewInvalidArgumentError("routerOptions", "is nil")
	}
	if ro.MaxRequestBodySize < 0 {
		return errs.NewInvalidArgumentError("maxRequestBodySize", "must be greater or equal than zero")
	}
	if !utils.IsNil(ro.CORS) {
		if err := ro.CORS.Validate(); err != nil {
			return err
		}
	}

	return nil
}

// GetOptions возвращает указатель на текущий экземпляр [RouterOptions] (реализация [RouterOptionsHolder]).
func (ro *RouterOptions) GetOptions() *RouterOptions {
	return ro
}

// WithRouterAuthProviders задаёт цепочку провайдеров HTTP-аутентификации.
func WithRouterAuthProviders[T RouterOptionsHolder](providers ...*auth.HTTPAuthProvider) RouterOption[T] {
	return func(t T) {
		t.GetOptions().AuthProviders = slices.Clone(providers)
	}
}

// WithRouterCORS настраивает политику CORS с помощью набора функциональных опций [CORSOption].
func WithRouterCORS[T RouterOptionsHolder](options ...CORSOption) RouterOption[T] {
	return func(t T) {
		opts := NewCORSOptions()
		for _, option := range options {
			option(opts)
		}
		t.GetOptions().CORS = opts
	}
}

// WithRouterNonSecurePaths задаёт матчеры путей, исключаемых из обязательной аутентификации.
func WithRouterNonSecurePaths[T RouterOptionsHolder](matchers *PathMatchers) RouterOption[T] {
	return func(t T) {
		t.GetOptions().NonSecurePaths = matchers
	}
}

// WithRouterSecurePaths задаёт матчеры путей, требующих обязательной аутентификации.
func WithRouterSecurePaths[T RouterOptionsHolder](matchers *PathMatchers) RouterOption[T] {
	return func(t T) {
		t.GetOptions().SecurePaths = matchers
	}
}

// WithRouterMaxRequestBodySize задаёт максимальный допустимый размер тела входящего HTTP-запроса в байтах.
func WithRouterMaxRequestBodySize[T RouterOptionsHolder](size int) RouterOption[T] {
	return func(t T) {
		t.GetOptions().MaxRequestBodySize = size
	}
}

// WithRouterMiddleware задаёт пользовательский конвейер HTTP middleware, заменяющий конвейер по умолчанию.
func WithRouterMiddleware[T RouterOptionsHolder](middleware func(http.Handler) http.Handler) RouterOption[T] {
	return func(t T) {
		if utils.IsNil(middleware) {
			return
		}
		t.GetOptions().Middlewares = append(t.GetOptions().Middlewares, middleware)
	}
}

// WithRouterMount регистрирует монтируемый HTTP-обработчик по указанному префиксу пути
// с опциональным списком разрешённых ролей RBAC.
func WithRouterMount[T RouterOptionsHolder](mount *MountPoint) RouterOption[T] {
	return func(t T) {
		if utils.IsNil(mount) {
			return
		}
		t.GetOptions().Mounts = append(t.GetOptions().Mounts, mount)
	}
}

// WithRouterSkipAuth задаёт функцию-предикат для пропуска обязательной аутентификации
// входящих HTTP-запросов (например, для публичных эндпоинтов или системных проб).
func WithRouterSkipAuth[T RouterOptionsHolder](skipAuth func(r *http.Request) bool) RouterOption[T] {
	return func(t T) {
		t.GetOptions().SkipAuth = skipAuth
	}
}
