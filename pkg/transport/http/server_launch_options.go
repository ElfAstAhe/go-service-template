package http

import (
	"os"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// Значения параметров запуска HTTP-сервера по умолчанию.
const (
	DefaultServerLaunchSecure          bool   = false
	DefaultServerLaunchPrivateKeyPath  string = ""
	DefaultServerLaunchCertificatePath string = ""
	DefaultServerLaunchAddressInfo     string = "unknown"
	DefaultServerLaunchRunnerInfo      string = "unknown"
)

// ServerLaunchOption определяет функциональную опцию настройки [ServerLaunchOptions].
type ServerLaunchOption func(*ServerLaunchOptions)

// ServerLaunchOptions инкапсулирует параметры запуска и TLS-защиты HTTP-слушателя.
type ServerLaunchOptions struct {
	Secure          bool
	PrivateKeyPath  string
	CertificatePath string
	AddressInfo     string
	RunnerInfo      string
}

// NewServerLaunchOptions возвращает экземпляр [ServerLaunchOptions] со значениями по умолчанию.
func NewServerLaunchOptions() *ServerLaunchOptions {
	return &ServerLaunchOptions{
		Secure:          DefaultServerLaunchSecure,
		PrivateKeyPath:  DefaultServerLaunchPrivateKeyPath,
		CertificatePath: DefaultServerLaunchCertificatePath,
		AddressInfo:     DefaultServerLaunchAddressInfo,
		RunnerInfo:      DefaultServerLaunchRunnerInfo,
	}
}

// Validate проверяет согласованность параметров запуска HTTP-сервера и наличие файлов TLS-сертификатов.
//
// Возвращает [*errs.InvalidArgumentError], если структура равна nil либо при включённом режиме Secure
// не указаны или недоступны файлы приватного ключа и сертификата.
func (slo *ServerLaunchOptions) Validate() error {
	if utils.IsNil(slo) {
		return errs.NewInvalidArgumentError("serverLaunchOptions", "is nil")
	}
	if !slo.Secure {
		return nil
	}
	if slo.PrivateKeyPath == "" {
		return errs.NewInvalidArgumentError("privateKeyPath", "must not be empty")
	}
	if slo.CertificatePath == "" {
		return errs.NewInvalidArgumentError("certificatePath", "must not be empty")
	}
	// Проактивно проверяем доступность и целостность ключевой пары в файловой системе (Fail-Fast паттерн)
	if _, err := os.Stat(slo.PrivateKeyPath); err != nil {
		return errs.NewInvalidArgumentErrorChain("privateKeyPath", "must be a valid path", err)
	}
	if _, err := os.Stat(slo.CertificatePath); err != nil {
		return errs.NewInvalidArgumentErrorChain("certificatePath", "must be a valid path", err)
	}

	return nil
}

// WithLaunchSecure включает или отключает защищённый режим HTTPS (TLS).
func WithLaunchSecure(secure bool) ServerLaunchOption {
	return func(options *ServerLaunchOptions) {
		options.Secure = secure
	}
}

// WithLaunchPrivateKeyPath задаёт путь к файлу приватного TLS-ключа.
func WithLaunchPrivateKeyPath(path string) ServerLaunchOption {
	return func(options *ServerLaunchOptions) {
		options.PrivateKeyPath = path
	}
}

// WithLaunchCertificatePath задаёт путь к файлу TLS-сертификата сервера.
func WithLaunchCertificatePath(path string) ServerLaunchOption {
	return func(options *ServerLaunchOptions) {
		options.CertificatePath = path
	}
}

// WithLaunchAddressInfo задаёт текстовое описание сетевого адреса для логирования запуска.
func WithLaunchAddressInfo(info string) ServerLaunchOption {
	return func(options *ServerLaunchOptions) {
		options.AddressInfo = info
	}
}

// WithLaunchRunnerInfo задаёт идентификатор или описание раннера для логирования жизненного цикла.
func WithLaunchRunnerInfo(info string) ServerLaunchOption {
	return func(options *ServerLaunchOptions) {
		options.RunnerInfo = info
	}
}
