package grpc

import (
	"net"
	"strings"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// DefaultServerLaunchNetwork определяет сетевой протокол по умолчанию для прослушивания входящих gRPC-соединений.
const DefaultServerLaunchNetwork string = "tcp"

// ServerLaunchOption определяет функциональную опцию настройки [ServerLaunchOptions].
type ServerLaunchOption func(*ServerLaunchOptions)

// ServerLaunchOptions инкапсулирует параметры сетевого запуска gRPC-сервера:
// сетевой протокол и адрес для создания слушателя либо готовый экземпляр [net.Listener].
type ServerLaunchOptions struct {
	Network    string
	Address    string
	Listener   net.Listener
	RunnerInfo string
}

// NewServerLaunchOptions возвращает экземпляр [ServerLaunchOptions] со значениями по умолчанию.
func NewServerLaunchOptions() *ServerLaunchOptions {
	return &ServerLaunchOptions{
		Network:    DefaultServerLaunchNetwork,
		Address:    "",
		Listener:   nil,
		RunnerInfo: "",
	}
}

// Validate проверяет корректность параметров сетевого запуска gRPC-сервера.
//
// Возвращает ошибку, если структура равна nil либо одновременно не заданы ни адрес, ни готовый [net.Listener].
func (lo *ServerLaunchOptions) Validate() error {
	if utils.IsNil(lo) {
		return errs.NewTlCommonError("ServerLaunchOptions.Validate", "server launch options is nil", nil)
	}

	hasAddress := strings.TrimSpace(lo.Address) != ""
	hasListener := !utils.IsNil(lo.Listener)

	if !hasAddress && !hasListener {
		return errs.NewTlCommonError("ServerLaunchOptions.Validate", "either address or listener must be specified", nil)
	}
	if !hasListener && strings.TrimSpace(lo.Network) == "" {
		return errs.NewTlCommonError("ServerLaunchOptions.Validate", "network must not be empty when listener is not provided", nil)
	}

	return nil
}

// WithLaunchNetwork задаёт сетевой протокол для создания слушателя (например, "tcp" или "unix").
func WithLaunchNetwork(network string) ServerLaunchOption {
	return func(lo *ServerLaunchOptions) {
		lo.Network = network
	}
}

// WithLaunchAddress задаёт сетевой адрес для прослушивания входящих соединений (например, ":50051").
func WithLaunchAddress(address string) ServerLaunchOption {
	return func(lo *ServerLaunchOptions) {
		lo.Address = address
	}
}

// WithLaunchListener инжектирует предварительно созданный экземпляр [net.Listener]
// (например, [bufconn.Listener] для интеграционных тестов или кастомный сокет).
func WithLaunchListener(listener net.Listener) ServerLaunchOption {
	return func(lo *ServerLaunchOptions) {
		lo.Listener = listener
	}
}

// WithLaunchRunnerInfo задаёт идентификатор раннера для контекстного логирования при запуске слушателя.
func WithLaunchRunnerInfo(info string) ServerLaunchOption {
	return func(lo *ServerLaunchOptions) {
		lo.RunnerInfo = info
	}
}
