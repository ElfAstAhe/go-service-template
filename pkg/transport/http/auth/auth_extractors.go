package auth

import (
	"net/http"

	"github.com/ElfAstAhe/go-service-template/pkg/auth"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	pkghlpjwt "github.com/ElfAstAhe/go-service-template/pkg/helper/jwt"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// ====================================================================
// Готовые экстракторы под JWT, Basic и Cert (mTLS)
// ====================================================================

// NewHTTPJWTExtractor адаптирует pkghlpjwt.HTTPExtractor под конвейер AuthMiddleware.
func NewHTTPJWTExtractor(extractor *pkghlpjwt.HTTPExtractor, headerName, cookieName string) HTTPCredentialsExtractor {
	return func(r *http.Request) (any, error) {
		if utils.IsNil(extractor) {
			return nil, errs.NewInvalidArgumentError("extractor", "is required")
		}
		token, err := extractor.TokenFromRequestHeader(r, headerName)
		if err != nil {
			token, err = extractor.TokenFromRequestCookie(r, cookieName)
			if err != nil {
				return nil, errs.NewTlCredentialsNotFoundErrorWithError("jwt", err)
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
			return nil, errs.NewTlCredentialsNotFoundErrorWithError("basic", errs.NewCommonError("basic auth required", nil))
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
			return nil, errs.NewTlCredentialsNotFoundErrorWithError("certificate", errs.NewCommonError("certificate required", nil))
		}

		return &auth.CertCredentials{
			Certificate: r.TLS.PeerCertificates[0],
		}, nil
	}
}
