package http

import (
	"crypto/tls"
	"time"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// Значения параметров HTTP-сервера по умолчанию.
const (
	DefaultServerAddress           string        = "localhost:8080"
	DefaultServerReadTimeout       time.Duration = 5 * time.Second
	DefaultServerReadHeaderTimeout time.Duration = 2 * time.Second
	DefaultServerWriteTimeout      time.Duration = 10 * time.Second
	DefaultServerIdleTimeout       time.Duration = 30 * time.Second
	DefaultServerMaxHeaderBytes    int           = 1 << 20 // 1 MB
)

// ServerOptionsHolder обеспечивает доступ к встроенному экземпляру [ServerOptions].
// Любая прикладная структура опций, встроившая *ServerOptions, реализует этот интерфейс автоматически.
type ServerOptionsHolder interface {
	GetOptions() *ServerOptions
	Validate() error
}

// ServerOption определяет строго типизированную функциональную опцию настройки HTTP-сервера.
type ServerOption[T ServerOptionsHolder] func(T)

// ServerOptions инкапсулирует сетевые параметры, таймауты и корневой роутер HTTP-сервера.
type ServerOptions struct {
	Address           string
	ReadTimeout       time.Duration
	ReadHeaderTimeout time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
	MaxHeaderBytes    int
	Router            Router
	TLSConfig         *tls.Config
}

var _ ServerOptionsHolder = (*ServerOptions)(nil)

// NewServerOptions возвращает экземпляр [ServerOptions] со значениями по умолчанию.
func NewServerOptions() *ServerOptions {
	return &ServerOptions{
		Address:           DefaultServerAddress,
		ReadTimeout:       DefaultServerReadTimeout,
		ReadHeaderTimeout: DefaultServerReadHeaderTimeout,
		WriteTimeout:      DefaultServerWriteTimeout,
		IdleTimeout:       DefaultServerIdleTimeout,
		MaxHeaderBytes:    DefaultServerMaxHeaderBytes,
	}
}

// GetOptions возвращает указатель на текущий экземпляр [ServerOptions] (реализация [ServerOptionsHolder]).
func (so *ServerOptions) GetOptions() *ServerOptions {
	return so
}

// Validate проверяет согласованность параметров HTTP-сервера.
//
// Возвращает [*errs.InvalidArgumentError], если структура равна nil, не задан адрес или роутер
// либо указаны неположительные таймауты.
func (so *ServerOptions) Validate() error {
	if utils.IsNil(so) {
		return errs.NewInvalidArgumentError("serverOptions", "is nil")
	}
	if so.Address == "" {
		return errs.NewInvalidArgumentError("address", "must not be empty")
	}
	if utils.IsNil(so.Router) {
		return errs.NewInvalidArgumentError("router", "is required")
	}
	if so.ReadTimeout <= 0 {
		return errs.NewInvalidArgumentError("readTimeout", "must be greater than zero")
	}
	if so.ReadHeaderTimeout < 0 {
		return errs.NewInvalidArgumentError("readHeaderTimeout", "must be greater or equal than zero")
	}
	if so.WriteTimeout <= 0 {
		return errs.NewInvalidArgumentError("writeTimeout", "must be greater than zero")
	}
	if so.IdleTimeout <= 0 {
		return errs.NewInvalidArgumentError("idleTimeout", "must be greater than zero")
	}
	if so.MaxHeaderBytes < 0 {
		return errs.NewInvalidArgumentError("maxHeaderBytes", "must be greater or equal than zero")
	}

	return nil
}

// WithServerAddress задаёт сетевой адрес и порт прослушивания HTTP-сервера (например, ":8080").
func WithServerAddress[T ServerOptionsHolder](address string) ServerOption[T] {
	return func(t T) {
		t.GetOptions().Address = address
	}
}

// WithServerRouter задаёт корневой роутер ([Router]) для обработки входящих HTTP-запросов.
func WithServerRouter[T ServerOptionsHolder](router Router) ServerOption[T] {
	return func(t T) {
		t.GetOptions().Router = router
	}
}

// WithServerReadTimeout задаёт максимальное время чтения всего входящего запроса, включая тело.
func WithServerReadTimeout[T ServerOptionsHolder](timeout time.Duration) ServerOption[T] {
	return func(t T) {
		t.GetOptions().ReadTimeout = timeout
	}
}

// WithServerReadHeaderTimeout задаёт максимальное время чтения заголовков входящего запроса (защита от Slowloris).
func WithServerReadHeaderTimeout[T ServerOptionsHolder](timeout time.Duration) ServerOption[T] {
	return func(t T) {
		t.GetOptions().ReadHeaderTimeout = timeout
	}
}

// WithServerWriteTimeout задаёт максимальное время записи HTTP-ответа клиенту.
func WithServerWriteTimeout[T ServerOptionsHolder](timeout time.Duration) ServerOption[T] {
	return func(t T) {
		t.GetOptions().WriteTimeout = timeout
	}
}

// WithServerIdleTimeout задаёт максимальное время ожидания следующего запроса при включённом Keep-Alive.
func WithServerIdleTimeout[T ServerOptionsHolder](timeout time.Duration) ServerOption[T] {
	return func(t T) {
		t.GetOptions().IdleTimeout = timeout
	}
}

// WithServerMaxHeaderBytes задаёт максимальный размер заголовков входящего HTTP-запроса в байтах.
func WithServerMaxHeaderBytes[T ServerOptionsHolder](maxBytes int) ServerOption[T] {
	return func(t T) {
		t.GetOptions().MaxHeaderBytes = maxBytes
	}
}

// WithServerTLSConfig задаёт кастомную конфигурацию настройки TLS
func WithServerTLSConfig[T ServerOptionsHolder](tlsConfig *tls.Config) ServerOption[T] {
	return func(t T) {
		t.GetOptions().TLSConfig = tlsConfig
	}
}
