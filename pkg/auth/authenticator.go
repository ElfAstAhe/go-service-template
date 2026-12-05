package auth

import (
	"context"
)

// Authenticator определяет общий контракт механизма аутентификации,
// выполняющего проверку переданных учётных данных и возвращающего верифицированный [Subject].
type Authenticator interface {
	// Authenticate проверяет переданные учётные данные credentials (например, [*BasicCredentials],
	// [*CertCredentials] или строковый токен) в рамках контекста ctx.
	//
	// При успешной проверке возвращает ненулевой экземпляр [Subject].
	// Если тип учётных данных не поддерживается, данные невалидны или проверка не пройдена,
	// возвращает ошибку аутентификации.
	Authenticate(ctx context.Context, credentials any) (*Subject, error)
}
