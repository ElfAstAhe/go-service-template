package metrics

import (
	"context"
	"strings"
	"time"

	pkgauth "github.com/ElfAstAhe/go-service-template/pkg/auth"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/infra/metrics"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// Authenticator является декоратором над [pkgauth.Authenticator],
// фиксирующим количество попыток и длительность проверки аутентификации в Prometheus.
type Authenticator struct {
	provider string
	delegate pkgauth.Authenticator
}

var _ pkgauth.Authenticator = (*Authenticator)(nil)

// NewAuthenticator оборачивает переданный delegate в метрик-декоратор с указанным именем провайдера.
func NewAuthenticator(provider string, delegate pkgauth.Authenticator) (*Authenticator, error) {
	trimmedProvider := strings.TrimSpace(provider)
	if trimmedProvider == "" {
		return nil, errs.NewInvalidArgumentError("provider", "is required")
	}
	if utils.IsNil(delegate) {
		return nil, errs.NewInvalidArgumentError("delegate", "is required")
	}

	return &Authenticator{
		provider: trimmedProvider,
		delegate: delegate,
	}, nil
}

// Authenticate делегирует проверку учётных данных нижележащему [pkgauth.Authenticator]
// и записывает результат и время выполнения через функции пакета [metrics].
func (a *Authenticator) Authenticate(ctx context.Context, credentials any) (*pkgauth.Subject, error) {
	if utils.IsNil(a) || utils.IsNil(a.delegate) {
		return nil, errs.NewUtlAuthError("metrics authenticator delegate is nil", nil)
	}

	start := time.Now()
	subj, err := a.delegate.Authenticate(ctx, credentials)
	elapsed := time.Since(start).Seconds()

	result := metrics.AuthResultSuccess
	if err != nil {
		result = metrics.AuthResultFailure
	} else if utils.IsNil(subj) {
		result = metrics.AuthResultNilSubject
	}

	metrics.IncAuthAttempt(a.provider, result)
	metrics.ObserveAuthDuration(a.provider, result, elapsed)

	return subj, err
}
