package gorilla

import (
	"net/http"

	pkghttp "github.com/ElfAstAhe/go-service-template/pkg/transport/http"
)

// MiddlewareBuilder определяет фабрику создания HTTP middleware с доступом к экземпляру [Router].
type MiddlewareBuilder func(*Router) func(http.Handler) http.Handler

// WithRouterMiddleware добавляет фабрику [MiddlewareBuilder] в конвейер middleware роутера.
func WithRouterMiddleware[T pkghttp.RouterOptionsHolder](builder MiddlewareBuilder) pkghttp.RouterOption[T] {
	return func(t T) {
		t.GetOptions().Middlewares = append(t.GetOptions().Middlewares, builder)
	}
}
