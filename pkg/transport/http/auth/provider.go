package auth

import (
	"net/http"
	"strings"

	"github.com/ElfAstAhe/go-service-template/pkg/auth"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// HTTPCredentialsExtractor определяет сигнатуру функции извлечения сырых учётных данных из HTTP-запроса.
//
// Если в запросе отсутствуют учётные данные поддерживаемого формата (например, нет заголовка Authorization
// или используется другая схема аутентификации), функция должна возвращать [*CredentialsNotFoundError],
// чтобы конвейер аутентификации мог передать запрос следующему провайдеру.
type HTTPCredentialsExtractor func(r *http.Request) (any, error)

// HTTPAuthProvider связывает транспортный механизм извлечения учётных данных из HTTP-запроса
// ([HTTPCredentialsExtractor]) с доменным верификатором субъекта ([auth.Authenticator]).
type HTTPAuthProvider struct {
	// Scheme is authentication scheme (jwt, basic, cert, etc.)
	Scheme string
	// Extract извлекает учётные данные из входящего HTTP-запроса.
	Extract HTTPCredentialsExtractor

	// Authenticator проверяет извлечённые учётные данные и возвращает аутентифицированного субъекта.
	Authenticator auth.Authenticator
}

// NewHTTPAuthProvider создает и валидирует новый экземпляр [HTTPAuthProvider].
//
// Возвращает [*errs.InvalidArgumentError], если credExtractor или authenticator не заданы (равны nil).
func NewHTTPAuthProvider(
	scheme string,
	credExtractor HTTPCredentialsExtractor,
	authenticator auth.Authenticator,
) (*HTTPAuthProvider, error) {
	if strings.TrimSpace(scheme) == "" {
		return nil, errs.NewInvalidArgumentError("scheme", "is empty and required")
	}
	if utils.IsNil(credExtractor) {
		return nil, errs.NewInvalidArgumentError("credExtractor", "is required")
	}
	if utils.IsNil(authenticator) {
		return nil, errs.NewInvalidArgumentError("authenticator", "is required")
	}

	return &HTTPAuthProvider{
		Scheme:        scheme,
		Extract:       credExtractor,
		Authenticator: authenticator,
	}, nil
}
