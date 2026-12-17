package grpc

import (
	"strings"
	"time"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// Значения параметров gRPC-раннера по умолчанию.
const (
	// DefaultRunnerName определяет имя gRPC-раннера по умолчанию.
	DefaultRunnerName string = "grpc-runner"

	// DefaultShutdownTimeout определяет таймаут плавной остановки (Graceful Shutdown) gRPC-сервера по умолчанию.
	DefaultShutdownTimeout time.Duration = 15 * time.Second
)

// RunnerOption определяет функциональную опцию настройки [RunnerOptions].
type RunnerOption func(*RunnerOptions)

// RunnerOptions инкапсулирует параметры жизненного цикла gRPC-раннера,
// конфигурацию сервера, параметры сетевого запуска и стратегии сборки/прослушивания.
type RunnerOptions struct {
	Name             string
	ShutdownTimeout  time.Duration
	ServerOptions    *ServerOptions
	LaunchOptions    *ServerLaunchOptions
	ServerFactory    ServerProducer  // Инжектированная стратегия сборки экземпляра сервера
	ServiceRegistrar ServiceRegister // Инжектированная стратегия регистрации gRPC-сервисов
	ServerLauncher   ServerLauncher  // Инжектированная стратегия запуска сетевого слушателя
}

// NewRunnerOptions возвращает экземпляр [RunnerOptions] со значениями и стратегиями по умолчанию.
func NewRunnerOptions() *RunnerOptions {
	return &RunnerOptions{
		Name:            DefaultRunnerName,
		ShutdownTimeout: DefaultShutdownTimeout,
		ServerOptions:   NewServerOptions(),
		LaunchOptions:   NewServerLaunchOptions(),
		ServerFactory:   ServerFactory,
		ServerLauncher:  LaunchServer,
	}
}

// Validate проверяет согласованность параметров gRPC-раннера, сервера и сетевого запуска.
//
// Возвращает ошибку, если структура равна nil, не заданы обязательные поля или стратегии,
// указан неположительный таймаут остановки либо невалидны опции сервера или запуска.
func (ro *RunnerOptions) Validate() error {
	if utils.IsNil(ro) {
		return errs.NewTlCommonError("RunnerOptions.Validate", "runner options is nil", nil)
	}
	if strings.TrimSpace(ro.Name) == "" {
		return errs.NewTlCommonError("RunnerOptions.Validate", "name must not be empty", nil)
	}
	if ro.ShutdownTimeout <= 0 {
		return errs.NewTlCommonError("RunnerOptions.Validate", "shutdown timeout must be greater than zero", nil)
	}
	if utils.IsNil(ro.ServerOptions) {
		return errs.NewTlCommonError("RunnerOptions.Validate", "server options is required", nil)
	}
	if err := ro.ServerOptions.Validate(); err != nil {
		return errs.NewTlCommonError("RunnerOptions.Validate", "server options validation failed", err)
	}
	if utils.IsNil(ro.LaunchOptions) {
		return errs.NewTlCommonError("RunnerOptions.Validate", "launch options is required", nil)
	}
	if err := ro.LaunchOptions.Validate(); err != nil {
		return errs.NewTlCommonError("RunnerOptions.Validate", "launch options validation failed", err)
	}
	if utils.IsNil(ro.ServerFactory) {
		return errs.NewTlCommonError("RunnerOptions.Validate", "server factory is required", nil)
	}
	if utils.IsNil(ro.ServiceRegistrar) {
		return errs.NewTlCommonError("RunnerOptions.Validate", "service registrar is required", nil)
	}
	if utils.IsNil(ro.ServerLauncher) {
		return errs.NewTlCommonError("RunnerOptions.Validate", "server launcher is required", nil)
	}

	return nil
}

// WithRunnerName задаёт уникальное строковое имя для gRPC-раннера
// (используется для изоляции контекстов логирования и метрик).
func WithRunnerName(name string) RunnerOption {
	return func(ro *RunnerOptions) {
		ro.Name = name
	}
}

// WithRunnerShutdownTimeout переопределяет таймаут плавного завершения (Graceful Shutdown) gRPC-сервера.
func WithRunnerShutdownTimeout(timeout time.Duration) RunnerOption {
	return func(ro *RunnerOptions) {
		ro.ShutdownTimeout = timeout
	}
}

// WithRunnerServerOptions создаёт и настраивает параметры gRPC-сервера с помощью опций [ServerOption].
func WithRunnerServerOptions(options ...ServerOption) RunnerOption {
	return func(ro *RunnerOptions) {
		opts := NewServerOptions()
		for _, option := range options {
			if option != nil {
				option(opts)
			}
		}
		ro.ServerOptions = opts
	}
}

// WithRunnerLaunchOptions создаёт и настраивает параметры сетевого запуска с помощью опций [ServerLaunchOption].
func WithRunnerLaunchOptions(options ...ServerLaunchOption) RunnerOption {
	return func(ro *RunnerOptions) {
		opts := NewServerLaunchOptions()
		for _, option := range options {
			if option != nil {
				option(opts)
			}
		}
		ro.LaunchOptions = opts
	}
}

// WithRunnerServerProducer инжектирует фабричную функцию (провайдер) для создания экземпляра gRPC-сервера.
func WithRunnerServerProducer(producer ServerProducer) RunnerOption {
	return func(ro *RunnerOptions) {
		ro.ServerFactory = producer
	}
}

// WithRunnerServiceRegistrar инжектирует функцию регистрации protobuf-сервисов в gRPC-рантайме.
func WithRunnerServiceRegistrar(register ServiceRegister) RunnerOption {
	return func(ro *RunnerOptions) {
		ro.ServiceRegistrar = register
	}
}

// WithRunnerServerLauncher инжектирует кастомную стратегию запуска сетевого слушателя gRPC-сервера.
func WithRunnerServerLauncher(launcher ServerLauncher) RunnerOption {
	return func(ro *RunnerOptions) {
		ro.ServerLauncher = launcher
	}
}
