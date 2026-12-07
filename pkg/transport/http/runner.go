package http

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"

	"github.com/ElfAstAhe/go-service-template/pkg/config/transport"
	"github.com/ElfAstAhe/go-service-template/pkg/container"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/logger"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// ServerProvider определяет сигнатуру фабричной функции-провайдера для сборки экземпляра веб-сервера.
type ServerProvider func(router Router, conf *transport.HTTPConfig) (*http.Server, error)

// ServerLauncher определяет сигнатуру функции запуска слушателя сетевых сокетов HTTP-сервера.
type ServerLauncher func(server *http.Server, conf *transport.HTTPConfig) error

// Runner реализует интерфейс [container.Runner], выступая в роли низкоуровневого оркестратора
// и диспетчера жизненного цикла HTTP/REST веб-сервера приложения.
//
// Инкапсулирует сетевые конфигурации пулов сокетов, инжектированные роутеры,
// кастомные лаунчеры и обеспечивает атомарную координацию фазы мягкого гашения (Graceful Shutdown).
type Runner struct {
	name           string                // Уникальное текстовое имя раннера для построения контекстов логирования
	router         Router                // Инжектированный сетевой роутер, предоставляющий http.Handler
	serverMu       sync.Mutex            // Мьютекс для потокобезопасного доступа к полю server
	server         *http.Server          // Живой низкоуровневый экземпляр веб-сервера стандартной библиотеки Go
	conf           *transport.HTTPConfig // Ссылка на конфигурационный паспорт параметров сетевого HTTP-слоя
	running        *atomic.Bool          // Атомарный флаг активности, защищающий от двойного запуска/останова
	serverProvider ServerProvider        // Инжектированная стратегия сборки параметров сервера
	serverLauncher ServerLauncher        // Инжектированная стратегия запуска сетевого слушателя
	log            logger.Logger         // Изолированный структурированный логгер компонента
}

// Гарантируем строгое соответствие контракту Runner на этапе компиляции.
var _ container.Runner = (*Runner)(nil)

// NewRunner — фабричный конструктор HTTP-раннера фреймворка.
// Применяет пачку функциональных опций Fluent API и производит обязательную оборонительную валидацию (Guard Clauses).
func NewRunner(
	opts ...Option,
) (*Runner, error) {
	res := &Runner{
		name:    "default http",
		conf:    transport.NewDefaultHTTPConfig(),
		running: new(atomic.Bool),
	}
	res.running.Store(false)

	for _, option := range opts {
		option(res)
	}

	if utils.IsNil(res.router) {
		return nil, errs.NewTlCommonError("NewRunner", "router not applied", nil)
	}

	if utils.IsNil(res.serverProvider) {
		res.serverProvider = res.defaultServerProvider
	}
	if utils.IsNil(res.serverLauncher) {
		res.serverLauncher = res.defaultServerLauncher
	}
	res.log = logger.GetLogger(res.name)

	return res, nil
}

// Start осуществляет сборку и непосредственный запуск HTTP сетевого слушателя сокетов.
// ВНИМАНИЕ! Данный метод является блокирующим (блокирует горутину вызова бесконечным Event Loop сервера).
// Корректно обрабатывает каноничную ошибку закрытия сокета [http.ErrServerClosed].
func (r *Runner) Start(ctx context.Context) error {
	r.log.Debugf("Runner.Start %s start", r.GetName())
	defer r.log.Debugf("Runner.Start %s finish", r.GetName())

	if !r.running.CompareAndSwap(false, true) {
		return nil
	}

	// Шаг 1: Потокобезопасная аллокация сервера через инжектированный провайдер
	srv, err := r.serverProvider(r.router, r.conf)
	if err != nil {
		r.running.Store(false)
		return errs.NewTlCommonError("Runner.Start", fmt.Sprintf("runner %s create http server failed", r.GetName()), err)
	}

	r.serverMu.Lock()
	// На случай, если Stop был вызван во время выполнения serverProvider
	if !r.running.Load() {
		r.serverMu.Unlock()
		return nil
	}
	r.server = srv
	r.serverMu.Unlock()

	// Шаг 2: Запуск бесконечного цикла прослушивания входящих сетевых TLS/Plain соединений
	err = r.serverLauncher(srv, r.conf)
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		r.running.Store(false)
		return errs.NewTlCommonError("Runner.Start", fmt.Sprintf("runner %s http server listen failed", r.GetName()), err)
	}

	return nil
}

// Stop инициирует процедуру каноничного мягкого гашения (Graceful Shutdown) веб-сервера.
// Вырезает ссылку на активный сервер, создает изолированный контекст с таймаутом ShutdownTimeout
// и плавно дожидается завершения обслуживания всех текущих сетевых HTTP-сессий клиентов.
func (r *Runner) Stop(stopCtx context.Context) error {
	r.log.Debugf("Runner.Stop %s start", r.GetName())
	defer r.log.Debugf("Runner.Stop %s finish", r.GetName())

	if !r.running.CompareAndSwap(true, false) {
		return nil
	}

	r.serverMu.Lock()
	srv := r.server
	r.server = nil
	r.serverMu.Unlock()

	if srv == nil {
		return nil
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(stopCtx, r.conf.ShutdownTimeout)
	defer shutdownCancel()

	err := srv.Shutdown(shutdownCtx)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			r.log.Warn("http server shutdown timed out (force close)")
		} else {
			r.log.Errorf("http server shutdown with error [%v]", err)
		}

		return errs.NewTlCommonError("Runner.Stop", "http server shutdown with error", err)
	}
	r.log.Info("http server shutdown gracefully complete")

	return nil
}

// GetName возвращает уникальное строковое наименование текущего экземпляра раннера.
func (r *Runner) GetName() string {
	return r.name
}

// IsRunning возвращает текущий атомарный статус активности HTTP сокета (true — работает и принимает трафик).
func (r *Runner) IsRunning() bool {
	return r.running.Load()
}

// defaultServerProvider — внутренний (неэкспортируемый) базовый сборщик параметров [http.Server].
func (r *Runner) defaultServerProvider(router Router, conf *transport.HTTPConfig) (*http.Server, error) {
	r.log.Debugf("Runner.defaultServerProvider %s start", r.GetName())
	defer r.log.Debugf("Runner.defaultServerProvider %s finish", r.GetName())

	return &http.Server{
		Addr:         conf.Address,
		Handler:      router.GetRouter(),
		ReadTimeout:  conf.ReadTimeout,
		WriteTimeout: conf.WriteTimeout,
		IdleTimeout:  conf.IdleTimeout,
	}, nil
}

// defaultServerLauncher — внутренний (неэкспортируемый) базовый исполнитель ListenAndServe сетевого сокета.
func (r *Runner) defaultServerLauncher(server *http.Server, conf *transport.HTTPConfig) error {
	r.log.Debugf("Runner.defaultServerLauncher %s start", r.GetName())
	defer r.log.Debugf("Runner.defaultServerLauncher %s finish", r.GetName())

	if conf.Secure {
		r.log.Infof("Runner.defaultServerLauncher %s http secure listen %s", r.GetName(), conf.Address)
		return server.ListenAndServeTLS(conf.CertificatePath, conf.PrivateKeyPath)
	}

	r.log.Infof("Runner.defaultServerLauncher %s http nonsecure listen %s", r.GetName(), conf.Address)
	return server.ListenAndServe()
}
