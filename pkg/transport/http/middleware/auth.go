package middleware

import (
	"errors"
	"net/http"
	"slices"
	"strings"

	pkgauth "github.com/ElfAstAhe/go-service-template/pkg/auth"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/logger"
	"github.com/ElfAstAhe/go-service-template/pkg/transport/http/auth"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// HTTPAuthSkipFunc определяет сигнатуру предиката исключения запроса из строгой аутентификации.
// Возвращает true, если запрос без учётных данных допускается как [pkgauth.Guest].
type HTTPAuthSkipFunc func(*http.Request) bool

// HTTPAuthErrorHandler позволяет кастомизировать формат JSON/текстового ответа при ошибке 401.
type HTTPAuthErrorHandler func(http.ResponseWriter, *http.Request, error)

// AuthMiddleware создаёт стандартный net/http middleware для аутентификации запросов.
//
// Последовательно опрашивает провайдеры из providers для извлечения субъекта.
// Если аутентификация не выполнена:
//   - в строгом режиме (strict == true и skipAuth вернул false/nil) выставляет заголовок WWW-Authenticate
//     (RFC 7235) на основе схем провайдеров и возвращает ошибку через errHandler;
//   - в нестрогом режиме (strict == false или skipAuth вернул true) устанавливает [pkgauth.Guest] и пропускает запрос дальше.
func AuthMiddleware(
	providers []*auth.HTTPAuthProvider,
	strict bool,
	skipAuth HTTPAuthSkipFunc,
	errHandler HTTPAuthErrorHandler,
) func(http.Handler) http.Handler {
	if utils.IsNil(errHandler) {
		errHandler = defaultHTTPAuthErrorHandler
	}
	log := logger.GetLogger("auth middleware")

	// Фильтруем валидные провайдеры и собираем заголовок WWW-Authenticate один раз при инициализации
	chain := make([]*auth.HTTPAuthProvider, 0, len(providers))
	schemes := make([]string, 0, len(providers))
	for _, p := range providers {
		if !utils.IsNil(p) && !utils.IsNil(p.Extract) && !utils.IsNil(p.Authenticator) {
			chain = append(chain, p)
			if s := strings.TrimSpace(p.Scheme); s != "" && !slices.Contains(schemes, s) {
				schemes = append(schemes, s)
			}
		}
	}
	wwwAuthenticate := strings.Join(schemes, ", ")

	reject := func(w http.ResponseWriter, r *http.Request, err error) {
		if wwwAuthenticate != "" && w.Header().Get("WWW-Authenticate") == "" {
			w.Header().Set("WWW-Authenticate", wwwAuthenticate)
		}
		errHandler(w, r, err)
	}

	log.Infof("supported auth providers: %v", len(chain))
	for _, prov := range chain {
		log.Infof("auth provider: %s", prov.Scheme)
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			log.Debug("handler started")
			defer log.Debug("handler finished")

			// 1. Если субъект уже установлен выше по цепочке — пропускаем дальше
			subj, err := pkgauth.FromContext(r.Context())
			if err == nil && !utils.IsNil(subj) && subj.IsAuthenticated() {
				next.ServeHTTP(w, r)
				return
			}

			allowGuest := !strict || (!utils.IsNil(skipAuth) && skipAuth(r))

			// 2. Пытаемся аутентифицировать запрос через цепочку провайдеров
			for _, p := range chain {
				creds, err := p.Extract(r)
				if err != nil {
					if _, ok := errors.AsType[*errs.TlCredentialsNotFoundError](err); ok {
						continue
					}
					if allowGuest {
						log.Debugf("credentials extraction failed in non-strict mode [%s %s], fallback to guest: %v", r.Method, r.URL.Path, err)
						break
					}
					log.Debugf("credentials extraction failed [%s %s]: %v", r.Method, r.URL.Path, err)
					reject(w, r, err)
					return
				}

				subject, err := p.Authenticator.Authenticate(r.Context(), creds)
				if err != nil {
					if allowGuest {
						log.Debugf("authentication failed in non-strict mode [%s %s], fallback to guest: %v", r.Method, r.URL.Path, err)
						break
					}
					log.Debugf("authentication failed [%s %s]: %v", r.Method, r.URL.Path, err)
					reject(w, r, err)
					return
				}
				if utils.IsNil(subject) {
					if allowGuest {
						log.Warnf("authenticator returned nil subject in non-strict mode [%s %s], fallback to guest", r.Method, r.URL.Path)
						break
					}
					log.Warnf("authenticator returned nil subject [%s %s]", r.Method, r.URL.Path)
					reject(w, r, errs.NewUtlAuthError("authenticator returned nil subject", nil))
					return
				}

				subjCtx := pkgauth.WithSubject(r.Context(), subject)
				next.ServeHTTP(w, r.WithContext(subjCtx))
				return
			}

			// 3. Аутентификация не выполнена: решаем, пускать ли гостя
			if !allowGuest {
				log.Debugf("authentication credentials required [%s %s]", r.Method, r.URL.Path)
				reject(w, r, errs.NewUtlAuthError("authentication credentials required", nil))
				return
			}

			guestCtx := pkgauth.WithSubject(r.Context(), pkgauth.Guest)
			next.ServeHTTP(w, r.WithContext(guestCtx))
		})
	}
}

func defaultHTTPAuthErrorHandler(w http.ResponseWriter, _ *http.Request, _ error) {
	http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
}
