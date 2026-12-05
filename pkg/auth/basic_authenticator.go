package auth

import (
	"context"
	"strings"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// BasicVerifyFunc определяет функцию проверки пары логин/пароль (локально или через внешний Auth-сервис/кэш)
// и возврата верифицированного доменного [Subject].
type BasicVerifyFunc func(ctx context.Context, username, password string) (*Subject, error)

// BasicAuthenticator реализует интерфейс [Authenticator] для аутентификации по схеме Basic Auth:
// проверяет непустые учётные данные ([BasicCredentials]) и делегирует верификацию пары логин/пароль
// функции [BasicVerifyFunc].
type BasicAuthenticator struct {
	verify BasicVerifyFunc
}

var _ Authenticator = (*BasicAuthenticator)(nil)

// NewBasicAuthenticator создает и инициализирует новый экземпляр [BasicAuthenticator].
//
// Параметр verify является обязательным и отвечает за проверку логина и пароля,
// а также формирование доменного [Subject]. Возвращает ошибку некорректного аргумента,
// если verify равен nil.
func NewBasicAuthenticator(verify BasicVerifyFunc) (*BasicAuthenticator, error) {
	if verify == nil {
		return nil, errs.NewInvalidArgumentError("verify", "is required")
	}

	return &BasicAuthenticator{verify: verify}, nil
}

// Authenticate выполняет аутентификацию пользователя на основе учётных данных [BasicCredentials].
//
// Метод ожидает в credentials ненулевой указатель [*BasicCredentials] с заполненными полями
// Username и Password, после чего вызывает [BasicVerifyFunc] для проверки учётных данных и получения [Subject].
// При неверном типе учётных данных, пустом логине или пароле, ошибке проверки либо пустом субъекте
// возвращает ошибку аутентификации.
func (ba *BasicAuthenticator) Authenticate(ctx context.Context, credentials any) (*Subject, error) {
	creds, ok := credentials.(*BasicCredentials)
	if !ok || creds == nil {
		return nil, errs.NewUtlAuthError("invalid credentials type: expected non-nil BasicCredentials", nil)
	}
	if strings.TrimSpace(creds.Username) == "" || creds.Password == "" {
		return nil, errs.NewUtlAuthError("username and password are required", nil)
	}

	subject, err := ba.verify(ctx, creds.Username, creds.Password)
	if err != nil {
		return nil, errs.NewUtlAuthError("basic authentication failed", err)
	}
	if utils.IsNil(subject) {
		return nil, errs.NewUtlAuthError("basic authentication returned empty subject", nil)
	}

	return subject, nil
}
