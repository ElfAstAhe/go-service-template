package http

import (
	"net/http"
	"slices"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/transport/http/auth"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
	"github.com/hellofresh/health-go/v5"
)

// Значения параметров HTTP-роутера по умолчанию.
const (
	DefaultRouterDebugPoint         bool = true
	DefaultRouterSwaggerPoint       bool = true
	DefaultRouterStatusPoint        bool = true
	DefaultRouterMetricsPoint       bool = true
	DefaultRouterMaxRequestBodySize int  = 1024 * 1024 * 4
)

// RouterOptionsHolder обеспечивает доступ к встроенному экземпляру [RouterOptions].
// Любая прикладная структура опций, встроившая *RouterOptions, реализует этот интерфейс автоматически.
type RouterOptionsHolder interface {
	GetOptions() *RouterOptions
}

// RouterOption определяет строго типизированную функциональную опцию настройки роутера.
type RouterOption[T RouterOptionsHolder] func(T)

// RouterOptions инкапсулирует параметры настройки HTTP-роутера, конвейера middleware,
// аутентификации и встроенных системных эндпоинтов.
type RouterOptions struct {
	MaxRequestBodySize int
	AuthProviders      []*auth.HTTPAuthProvider
	Middlewares        []func(http.Handler) http.Handler
	Mounts             map[string]http.Handler
	CORS               *CORSOptions
	NonSecurePaths     *PathMatchers
	SecurePaths        *PathMatchers
	Health             *health.Health
	Livez              LivezFunc
	Readyz             ReadyzFunc
	DebugPoint         bool
	SwaggerPoint       bool
	StatusPoint        bool
	MetricsPoint       bool
}

var _ RouterOptionsHolder = (*RouterOptions)(nil)

// NewRouterOptions возвращает экземпляр [RouterOptions] со значениями по умолчанию.
func NewRouterOptions() *RouterOptions {
	return &RouterOptions{
		MaxRequestBodySize: DefaultRouterMaxRequestBodySize,
		CORS:               NewCORSOptions(),
		DebugPoint:         DefaultRouterDebugPoint,
		SwaggerPoint:       DefaultRouterSwaggerPoint,
		StatusPoint:        DefaultRouterStatusPoint,
		MetricsPoint:       DefaultRouterMetricsPoint,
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

// WithRouterHealth задаёт агрегатор проверок состояния сервиса ([health.Health]).
func WithRouterHealth[T RouterOptionsHolder](health *health.Health) RouterOption[T] {
	return func(t T) {
		t.GetOptions().Health = health
	}
}

// WithRouterLivez задаёт функцию проверки жизнеспособности (liveness probe).
func WithRouterLivez[T RouterOptionsHolder](probe LivezFunc) RouterOption[T] {
	return func(t T) {
		t.GetOptions().Livez = probe
	}
}

// WithRouterReadyz задаёт функцию проверки готовности к приёму трафика (readiness probe).
func WithRouterReadyz[T RouterOptionsHolder](probe ReadyzFunc) RouterOption[T] {
	return func(t T) {
		t.GetOptions().Readyz = probe
	}
}

// WithRouterMaxRequestBodySize задаёт максимальный допустимый размер тела входящего HTTP-запроса в байтах.
func WithRouterMaxRequestBodySize[T RouterOptionsHolder](size int) RouterOption[T] {
	return func(t T) {
		t.GetOptions().MaxRequestBodySize = size
	}
}

// WithRouterMiddlewares задаёт пользовательский конвейер HTTP middleware, заменяющий конвейер по умолчанию.
func WithRouterMiddlewares[T RouterOptionsHolder](middlewares ...func(http.Handler) http.Handler) RouterOption[T] {
	return func(t T) {
		t.GetOptions().Middlewares = slices.Clone(middlewares)
	}
}

// WithRouterDebugPoint включает или отключает регистрацию отладочных эндпоинтов (например, pprof).
func WithRouterDebugPoint[T RouterOptionsHolder](enabled bool) RouterOption[T] {
	return func(t T) {
		t.GetOptions().DebugPoint = enabled
	}
}

// WithRouterSwaggerPoint включает или отключает регистрацию эндпоинтов Swagger / OpenAPI UI.
func WithRouterSwaggerPoint[T RouterOptionsHolder](enabled bool) RouterOption[T] {
	return func(t T) {
		t.GetOptions().SwaggerPoint = enabled
	}
}

// WithRouterStatusPoint включает или отключает регистрацию эндпоинтов состояния сервиса (health/livez/readyz).
func WithRouterStatusPoint[T RouterOptionsHolder](enabled bool) RouterOption[T] {
	return func(t T) {
		t.GetOptions().StatusPoint = enabled
	}
}

// WithRouterMetricsPoint включает или отключает регистрацию эндпоинта Prometheus-метрик.
func WithRouterMetricsPoint[T RouterOptionsHolder](enabled bool) RouterOption[T] {
	return func(t T) {
		t.GetOptions().MetricsPoint = enabled
	}
}
