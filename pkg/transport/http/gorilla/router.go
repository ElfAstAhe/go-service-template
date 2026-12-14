package gorilla

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/logger"
	pkghttp "github.com/ElfAstAhe/go-service-template/pkg/transport/http"
	pkgmware "github.com/ElfAstAhe/go-service-template/pkg/transport/http/middleware"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
	"github.com/gorilla/mux"
)

// Router реализует базовый HTTP-роутер на базе [mux.Router] с поддержкой глобального конвейера
// middleware, монтирования точек с RBAC-защитой и доступа к внутреннему мультиплексору.
type Router struct {
	router *mux.Router
	log    logger.Logger
	opts   *pkghttp.RouterOptions
}

var _ pkghttp.Router = (*Router)(nil)

// NewRouter создаёт и инициализирует HTTP-роутер на базе [mux.Router]
// с применением функциональных опций [pkghttp.RouterOption].
func NewRouter(options ...pkghttp.RouterOption[*pkghttp.RouterOptions]) (*Router, error) {
	opts := pkghttp.NewRouterOptions()
	for _, option := range options {
		if option != nil {
			option(opts)
		}
	}

	return NewRouterWithOptions(opts)
}

// NewRouterWithOptions создаёт и инициализирует HTTP-роутер на базе готового [pkghttp.RouterOptions].
// Удобен для прикладных роутеров-наследников, расширяющих [pkghttp.RouterOptions].
func NewRouterWithOptions(opts *pkghttp.RouterOptions) (*Router, error) {
	if utils.IsNil(opts) {
		return nil, errs.NewTlCommonError("NewRouterWithOptions", "router options is nil", nil)
	}
	if err := opts.Validate(); err != nil {
		return nil, errs.NewTlCommonError("NewRouterWithOptions", "options validation failed", err)
	}

	res := &Router{
		router: mux.NewRouter(),
		log:    logger.GetLogger("gorilla router"),
		opts:   opts,
	}

	if err := res.init(); err != nil {
		return nil, errs.NewTlCommonError("NewRouterWithOptions", "router initialization failed", err)
	}

	return res, nil
}

// GetRouter возвращает корневой [http.Handler] роутера (реализация [pkghttp.Router]).
func (r *Router) GetRouter() http.Handler {
	return r.router
}

// Mux возвращает внутренний мультиплексор [*mux.Router] для регистрации прикладных групп и маршрутов.
func (r *Router) Mux() *mux.Router {
	return r.router
}

// Opts возвращает применённые настройки роутера [*pkghttp.RouterOptions].
func (r *Router) Opts() *pkghttp.RouterOptions {
	return r.opts
}

func (r *Router) init() error {
	// 1. Глобальный конвейер middleware (строго до монтирования и регистрации маршрутов)
	if err := r.setupMiddleware(); err != nil {
		return errs.NewTlCommonError("Router.init", "setup middleware failed", err)
	}

	// 2. Системные и пользовательские монтируемые точки
	if err := r.setupMounts(); err != nil {
		return errs.NewTlCommonError("Router.init", "setup mounts failed", err)
	}

	return nil
}

func (r *Router) setupMiddleware() error {
	for _, item := range r.opts.Middlewares {
		if utils.IsNil(item) {
			continue
		}
		switch mw := item.(type) {
		case func(http.Handler) http.Handler:
			r.router.Use(mw)
		case MiddlewareBuilder:
			if built := mw(r); built != nil {
				r.router.Use(built)
			}
		case func(*Router) func(http.Handler) http.Handler:
			if built := mw(r); built != nil {
				r.router.Use(built)
			}
		default:
			return errs.NewInvalidArgumentError("middlewares", fmt.Sprintf("unsupported middleware type: %T", item))
		}
	}

	return nil
}

func (r *Router) setupMounts() error {
	mounted := make(map[string]struct{}, len(r.opts.Mounts))

	for _, mountPoint := range r.opts.Mounts {
		if utils.IsNil(mountPoint) {
			continue
		}

		pattern := normalizeMountPattern(mountPoint.Pattern)
		if pattern == "" {
			continue
		}
		if _, exists := mounted[pattern]; exists {
			continue
		}
		mounted[pattern] = struct{}{}

		// Если для стандартного пути явно передан nil — считаем точку принудительно отключённой
		if utils.IsNil(mountPoint.Handler) {
			continue
		}

		sub := r.router.PathPrefix(pattern).Subrouter()
		if len(mountPoint.Roles) > 0 {
			sub.Use(pkgmware.RequireAnyRole(nil, mountPoint.Roles...))
		}

		handler := mountPoint.Handler
		if pattern != "/" {
			handler = http.StripPrefix(pattern, handler)
		}
		sub.NewRoute().Handler(handler)

		r.log.Debugf("mounted handler at [%s]", pattern)
	}

	return nil
}

func normalizeMountPattern(pattern string) string {
	trimmed := strings.TrimSpace(pattern)
	if trimmed == "" {
		return ""
	}
	if !strings.HasPrefix(trimmed, "/") {
		trimmed = "/" + trimmed
	}
	if len(trimmed) > 1 {
		trimmed = strings.TrimRight(trimmed, "/")
	}

	return trimmed
}
