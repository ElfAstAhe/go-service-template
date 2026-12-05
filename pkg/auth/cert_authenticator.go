package auth

import (
	"context"
	"slices"
	"strings"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
)

// CertVerifyFunc резолвит доменный [Subject] по проверенному Common Name (CN) клиентского сертификата.
type CertVerifyFunc func(ctx context.Context, commonName string) (*Subject, error)

// CertAuthenticator реализует интерфейс [Authenticator] для mTLS-аутентификации:
// проверяет клиентский X.509-сертификат, валидирует его Common Name (CN) по белому списку
// разрешённых значений (если он задан) и формирует [Subject] через функцию проверки [CertVerifyFunc].
type CertAuthenticator struct {
	allowedCNs []string
	verify     CertVerifyFunc
}

var _ Authenticator = (*CertAuthenticator)(nil)

// NewCertAuthenticator создает и инициализирует новый экземпляр [CertAuthenticator].
//
// Параметр allowedCNs задаёт опциональный белый список разрешённых значений Common Name (CN);
// если срез пуст или равен nil, проверка ограничения по списку CN не выполняется.
// Параметр verify является обязательным и отвечает за сопоставление CN с доменным [Subject].
// Возвращает ошибку некорректного аргумента, если verify равен nil.
func NewCertAuthenticator(allowedCNs []string, verify CertVerifyFunc) (*CertAuthenticator, error) {
	if verify == nil {
		return nil, errs.NewInvalidArgumentError("verify", "is required")
	}
	return &CertAuthenticator{
		allowedCNs: slices.Clone(allowedCNs),
		verify:     verify,
	}, nil
}

// Authenticate выполняет аутентификацию на основе клиентского сертификата из [CertCredentials].
//
// Метод ожидает в credentials ненулевой указатель [*CertCredentials] с заполненным полем Certificate,
// проверяет непустое значение Subject.CommonName и его наличие в белом списке (если список задан),
// после чего вызывает [CertVerifyFunc] для получения [Subject].
// При неверном типе учетных данных, пустом или запрещённом CN, а также при ошибке резолва субъекта
// возвращает ошибку аутентификации.
func (ca *CertAuthenticator) Authenticate(ctx context.Context, credentials any) (*Subject, error) {
	creds, ok := credentials.(*CertCredentials)
	if !ok || creds == nil || creds.Certificate == nil {
		return nil, errs.NewUtlAuthError("invalid credentials type: expected non-nil CertCredentials", nil)
	}

	cn := strings.TrimSpace(creds.Certificate.Subject.CommonName)
	if cn == "" {
		return nil, errs.NewUtlAuthError("client certificate CommonName is empty", nil)
	}

	if len(ca.allowedCNs) > 0 && !slices.Contains(ca.allowedCNs, cn) {
		return nil, errs.NewUtlAuthError("client certificate CommonName is not allowed", nil)
	}

	subject, err := ca.verify(ctx, cn)
	if err != nil {
		return nil, errs.NewUtlAuthError("certificate authentication failed", err)
	}
	if subject == nil {
		return nil, errs.NewUtlAuthError("certificate authentication returned empty subject", nil)
	}

	return subject, nil
}
