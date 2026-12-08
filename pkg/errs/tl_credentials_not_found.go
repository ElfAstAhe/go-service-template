package errs

import (
	"fmt"
	"strings"
)

// TlCredentialsNotFoundError реализует стандартный интерфейс [error] и сигнализирует конвейеру
// аутентификации о том, что в HTTP-запросе отсутствуют учётные данные для указанного провайдера.
//
// Обрабатывается middleware аутентификации через [errors.AsType] как сигнал к переходу
// к следующему зарегистрированному провайдеру в цепочке.
type TlCredentialsNotFoundError struct {
	provider string // Имя или тип провайдера аутентификации (например, "Bearer", "Basic")
	err      error  // Исходная ошибка извлечения учётных данных (если имеется)
}

var _ error = (*TlCredentialsNotFoundError)(nil)

// NewTlCredentialsNotFoundError создает новый экземпляр [CredentialsNotFoundError]
// с указанием наименования провайдера аутентификации.
func NewTlCredentialsNotFoundError(provider string) *TlCredentialsNotFoundError {
	return &TlCredentialsNotFoundError{provider: provider}
}

// NewTlCredentialsNotFoundErrorWithError создает новый экземпляр [CredentialsNotFoundError]
// с указанием наименования провайдера и привязкой нижележащей ошибки извлечения учётных данных.
func NewTlCredentialsNotFoundErrorWithError(provider string, err error) *TlCredentialsNotFoundError {
	return &TlCredentialsNotFoundError{
		provider: provider,
		err:      err,
	}
}

// Error форматирует и возвращает человекочитаемое описание ошибки отсутствия учётных данных
// с указанием провайдера и корневой причины сбоя (если она задана).
func (tce *TlCredentialsNotFoundError) Error() string {
	if tce == nil {
		return "HTTP Auth: credentials not found"
	}

	msg := "HTTP Auth: credentials not found"
	if strings.TrimSpace(tce.provider) != "" {
		msg = fmt.Sprintf("%s, provider [%s]", msg, tce.provider)
	}
	if tce.err != nil {
		msg = fmt.Sprintf("%s: %v", msg, tce.err)
	}

	return msg
}

// Unwrap возвращает исходную нижележащую ошибку извлечения учётных данных.
// Обеспечивает совместимость со стандартным механизмом развёртывания цепочек ошибок ([errors.Is], [errors.AsType]).
func (tce *TlCredentialsNotFoundError) Unwrap() error {
	if tce == nil {
		return nil
	}

	return tce.err
}
