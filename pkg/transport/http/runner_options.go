package http

import (
	"net/http"
	"time"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// Значения параметров HTTP-раннера по умолчанию.
const (
	DefaultRunnerName      string        = "http-runner"
	DefaultShutdownTimeout time.Duration = 15 * time.Second
)

// RunnerOption определяет функциональную опцию настройки [RunnerOptions].
type RunnerOption[T ServerOptionsHolder] func(*RunnerOptions[T])

// RunnerOptions инкапсулирует параметры жизненного цикла HTTP-раннера,
// конфигурацию сервера, параметры запуска и стратегии сборки/прослушивания.
type RunnerOptions[T ServerOptionsHolder] struct {
	Name            string
	ShutdownTimeout time.Duration
	ServerOptions   T
	LaunchOptions   *ServerLaunchOptions
	ServerFactory   ServerProducer[T] // Инжектированная стратегия сборки экземпляра сервера
	ServerLauncher  ServerLauncher    // Инжектированная стратегия запуска сетевого слушателя
}

// NewRunnerOptions возвращает экземпляр [RunnerOptions] со значениями и стратегиями по умолчанию.
func NewRunnerOptions[T ServerOptionsHolder]() *RunnerOptions[T] {
	return &RunnerOptions[T]{
		Name:            DefaultRunnerName,
		ShutdownTimeout: DefaultShutdownTimeout,
		LaunchOptions:   NewServerLaunchOptions(),
		ServerFactory:   func(opts T) (*http.Server, error) { return ServerFactory(opts.GetOptions()) },
		ServerLauncher:  ServerLaunch,
	}
}

// Validate проверяет согласованность параметров HTTP-раннера, сервера и параметров запуска.
//
// Возвращает [*errs.InvalidArgumentError], если структура равна nil, не задано имя раннера,
// указан неположительный таймаут остановки либо невалидны опции сервера/запуска.
func (ro *RunnerOptions[T]) Validate() error {
	if utils.IsNil(ro) {
		return errs.NewInvalidArgumentError("runnerOptions", "is nil")
	}
	if ro.Name == "" {
		return errs.NewInvalidArgumentError("name", "must not be empty")
	}
	if ro.ShutdownTimeout <= 0 {
		return errs.NewInvalidArgumentError("shutdownTimeout", "must be greater than zero")
	}
	if utils.IsNil(ro.ServerOptions) {
		return errs.NewInvalidArgumentError("serverOptions", "is required")
	}
	if err := ro.ServerOptions.Validate(); err != nil {
		return err
	}
	if !utils.IsNil(ro.LaunchOptions) {
		if err := ro.LaunchOptions.Validate(); err != nil {
			return err
		}
	}
	if utils.IsNil(ro.ServerFactory) {
		return errs.NewInvalidArgumentError("serverFactory", "is required")
	}
	if utils.IsNil(ro.ServerLauncher) {
		return errs.NewInvalidArgumentError("serverLauncher", "is required")
	}

	return nil
}

// WithRunnerName задаёт уникальное строковое имя для HTTP-раннера
// (используется для изоляции контекстов логирования и метрик).
func WithRunnerName[T ServerOptionsHolder](name string) RunnerOption[T] {
	return func(r *RunnerOptions[T]) {
		r.Name = name
	}
}

// WithRunnerServerOptions создаёт и настраивает параметры HTTP-сервера с помощью фабрики и опций [ServerOption].
func WithRunnerServerOptions[T ServerOptionsHolder](factory func() T, options ...ServerOption[T]) RunnerOption[T] {
	return func(r *RunnerOptions[T]) {
		opts := factory()
		for _, option := range options {
			option(opts)
		}
		r.ServerOptions = opts
	}
}

// WithRunnerLaunchOptions создаёт и настраивает параметры запуска слушателя с помощью опций [ServerLaunchOption].
func WithRunnerLaunchOptions[T ServerOptionsHolder](options ...ServerLaunchOption) RunnerOption[T] {
	return func(r *RunnerOptions[T]) {
		opts := NewServerLaunchOptions()
		for _, option := range options {
			option(opts)
		}
		r.LaunchOptions = opts
	}
}

// WithRunnerServerProducer инжектирует фабричную функцию (провайдер) для кастомной сборки экземпляра веб-сервера.
func WithRunnerServerProducer[T ServerOptionsHolder](factory ServerProducer[T]) RunnerOption[T] {
	return func(r *RunnerOptions[T]) {
		r.ServerFactory = factory
	}
}

// WithRunnerServerLauncher инжектирует кастомную стратегию запуска сетевого слушателя
// (например, для TLS или мокирования сокетов в тестах).
func WithRunnerServerLauncher[T ServerOptionsHolder](launcher ServerLauncher) RunnerOption[T] {
	return func(r *RunnerOptions[T]) {
		r.ServerLauncher = launcher
	}
}

// WithRunnerShutdownTimeout переопределяет таймаут плавного завершения (Graceful Shutdown) HTTP-сервера.
func WithRunnerShutdownTimeout[T ServerOptionsHolder](timeout time.Duration) RunnerOption[T] {
	return func(r *RunnerOptions[T]) {
		r.ShutdownTimeout = timeout
	}
}
