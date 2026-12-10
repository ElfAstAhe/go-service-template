package middleware

import (
	"net/http"
	"slices"

	pkgauth "github.com/ElfAstAhe/go-service-template/pkg/auth"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/logger"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// RBACErrorHandler позволяет кастомизировать HTTP-ответ при отказе авторизации (401 / 403).
type RBACErrorHandler func(w http.ResponseWriter, r *http.Request, statusCode int, err error)

// RequireAnyRole возвращает HTTP middleware, проверяющее наличие у аутентифицированного субъекта
// хотя бы одной из указанных ролей (логика OR).
//
// Если список roles пуст, проверка ролей не выполняется.
// Если субъект не аутентифицирован, возвращает 401 Unauthorized.
// Если у субъекта отсутствует требуемая роль, возвращает 403 Forbidden.
func RequireAnyRole(errHandler RBACErrorHandler, roles ...string) func(http.Handler) http.Handler {
	if utils.IsNil(errHandler) {
		errHandler = defaultRBACErrorHandler
	}
	localRoles := slices.Clone(roles)
	log := logger.GetLogger("http rbac middleware")

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			log.Debug("RequireAnyRole start")
			defer log.Debug("RequireAnyRole finished")

			if len(localRoles) == 0 {
				next.ServeHTTP(w, r)
				return
			}

			subj, err := pkgauth.FromContext(r.Context())
			if err != nil || utils.IsNil(subj) || !subj.IsAuthenticated() {
				log.Debugf("unauthenticated access attempt to role-protected resource [%s %s]", r.Method, r.URL.Path)
				errHandler(w, r, http.StatusUnauthorized, errs.NewUtlAuthError("authentication required", err))
				return
			}

			if !subj.HasAnyRole(roles...) {
				log.Warnf("access denied for subject [%s] on [%s %s]: required one of roles %v", subj.ID, r.Method, r.URL.Path, roles)
				errHandler(w, r, http.StatusForbidden, errs.NewUtlAuthError("insufficient roles", nil))
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// RequireAllRoles возвращает HTTP middleware, проверяющее наличие у аутентифицированного субъекта
// всех указанных ролей одновременно (логика AND).
//
// Если список roles пуст, проверка ролей не выполняется.
// Если субъект не аутентифицирован, возвращает 401 Unauthorized.
// Если у субъекта отсутствует хотя бы одна из требуемых ролей, возвращает 403 Forbidden.
func RequireAllRoles(errHandler RBACErrorHandler, roles ...string) func(http.Handler) http.Handler {
	if utils.IsNil(errHandler) {
		errHandler = defaultRBACErrorHandler
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if len(roles) == 0 {
				next.ServeHTTP(w, r)
				return
			}

			log := logger.GetLogger("http rbac middleware")

			subj, err := pkgauth.FromContext(r.Context())
			if err != nil || utils.IsNil(subj) || !subj.IsAuthenticated() {
				log.Debugf("unauthenticated access attempt to role-protected resource [%s %s]", r.Method, r.URL.Path)
				errHandler(w, r, http.StatusUnauthorized, errs.NewUtlAuthError("authentication required", err))
				return
			}

			if !subj.HasAllRoles(roles...) {
				log.Warnf("access denied for subject [%s] on [%s %s]: required all roles %v", subj.ID, r.Method, r.URL.Path, roles)
				errHandler(w, r, http.StatusForbidden, errs.NewUtlAuthError("insufficient roles", nil))
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func defaultRBACErrorHandler(w http.ResponseWriter, _ *http.Request, statusCode int, _ error) {
	http.Error(w, http.StatusText(statusCode), statusCode)
}
