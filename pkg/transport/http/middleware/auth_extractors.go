package middleware

import (
	"net/http"

	"github.com/ElfAstAhe/go-service-template/pkg/auth"
	pkghlpjwt "github.com/ElfAstAhe/go-service-template/pkg/helper/jwt"
)

// ====================================================================
// Готовые экстракторы под JWT, Basic и Cert (mTLS)
// ====================================================================

// NewHTTPJWTExtractor адаптирует pkghlpjwt.HTTPExtractor под конвейер AuthMiddleware.
func NewHTTPJWTExtractor(extractor *pkghlpjwt.HTTPExtractor, headerName, cookieName string) HTTPCredentialsExtractor {
	return func(r *http.Request) (any, error) {
		token, err := extractor.TokenFromRequestCookie(r, cookieName)
		if err != nil {
			token, err = extractor.TokenFromRequestHeader(r, headerName)
			if err != nil {
				return nil, ErrCredentialsNotFound
			}
		}

		return &auth.JWTCredentials{
			Token: token,
		}, nil
	}
}

// NewHTTPBasicExtractor извлекает пару логин/пароль из заголовка Authorization: Basic.
func NewHTTPBasicExtractor() HTTPCredentialsExtractor {
	return func(r *http.Request) (any, error) {
		username, password, ok := r.BasicAuth()
		if !ok {
			return nil, ErrCredentialsNotFound
		}

		return &auth.BasicCredentials{
			Username: username,
			Password: password,
		}, nil
	}
}

// NewHTTPCertExtractor извлекает проверенный клиентский TLS-сертификат из соединения.
func NewHTTPCertExtractor() HTTPCredentialsExtractor {
	return func(r *http.Request) (any, error) {
		if r.TLS == nil || len(r.TLS.PeerCertificates) == 0 {
			return nil, ErrCredentialsNotFound
		}

		return &auth.CertCredentials{
			Certificate: r.TLS.PeerCertificates[0],
		}, nil
	}
}
