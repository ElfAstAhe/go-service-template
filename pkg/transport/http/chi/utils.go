package chi

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

// RoutePatternExtractor извлекает шаблон маршрута (например, "/api/v1/users/{id}")
// из контекста [chi] для использования в [middleware.MetricsMiddleware].
func RoutePatternExtractor(r *http.Request) string {
	if r == nil {
		return ""
	}
	if rctx := chi.RouteContext(r.Context()); rctx != nil {
		return rctx.RoutePattern()
	}
	return ""
}
