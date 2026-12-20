package auth

import (
	"context"
	"strings"

	"github.com/ElfAstAhe/go-service-template/pkg/auth"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// GRPCCredentialsExtractor определяет сигнатуру функции извлечения сырых учётных данных из входящего gRPC-контекста.
//
// Если в контексте (метаданных или peer-информации) отсутствуют учётные данные поддерживаемого формата,
// функция должна возвращать [*errs.TlCredentialsNotFoundError], чтобы конвейер аутентификации мог
// передать проверку следующему зарегистрированному провайдеру.
type GRPCCredentialsExtractor func(ctx context.Context) (any, error)

// GRPCAuthProvider связывает транспортный механизм извлечения учётных данных из gRPC-контекста
// ([GRPCCredentialsExtractor]) с доменным верификатором субъекта ([auth.Authenticator]).
type GRPCAuthProvider struct {
	// Scheme определяет наименование схемы аутентификации (например, "jwt", "basic", "cert").
	Scheme string

	// Extract извлекает учётные данные из входящего gRPC-контекста.
	Extract GRPCCredentialsExtractor

	// Authenticator проверяет извлечённые учётные данные и возвращает аутентифицированного субъекта.
	Authenticator auth.Authenticator
}

// NewGRPCAuthProvider создает и валидирует новый экземпляр [GRPCAuthProvider].
//
// Возвращает [*errs.InvalidArgumentError], если scheme пустой либо credExtractor или authenticator равны nil.
func NewGRPCAuthProvider(
	scheme string,
	credExtractor GRPCCredentialsExtractor,
	authenticator auth.Authenticator,
) (*GRPCAuthProvider, error) {
	if strings.TrimSpace(scheme) == "" {
		return nil, errs.NewInvalidArgumentError("scheme", "is empty and required")
	}
	if utils.IsNil(credExtractor) {
		return nil, errs.NewInvalidArgumentError("credExtractor", "is required")
	}
	if utils.IsNil(authenticator) {
		return nil, errs.NewInvalidArgumentError("authenticator", "is required")
	}

	return &GRPCAuthProvider{
		Scheme:        scheme,
		Extract:       credExtractor,
		Authenticator: authenticator,
	}, nil
}
