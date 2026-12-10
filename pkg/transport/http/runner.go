package http

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"

	"github.com/ElfAstAhe/go-service-template/pkg/container"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/logger"
)

// ServerProvider определяет сигнатуру фабричной функции-провайдера для сборки экземпляра веб-сервера.
type ServerProvider[T ServerOptionsHolder] func(options T) (*http.Server, error)

// ServerLauncher определяет сигнатуру функции запуска слушателя сетевых сокетов HTTP-сервера.
type ServerLauncher func(server *http.Server, opts *ServerLaunchOptions) error

// Runner реализует интерфейс [container.Runner], выступая в роли низкоуровневого оркестратора
// и диспетчера жизненного цикла HTTP/REST веб-сервера приложения.
//
// Инкапсулирует сетевые конфигурации пулов сокетов, инжектированные роутеры,
// кастомные лаунчеры и обеспечивает атомарную координацию фазы мягкого гашения (Graceful Shutdown).
type Runner[T ServerOptionsHolder] struct {
	opts     *RunnerOptions[T]
	serverMu sync.Mutex    // Мьютекс для потокобезопасного доступа к полю server
	server   *http.Server  // Живой низкоуровневый экземпляр веб-сервера стандартной библиотеки Go
	running  *atomic.Bool  // Атомарный флаг активности, защищающий от двойного запуска/останова
	log      logger.Logger // Изолированный структурированный логгер компонента
}

// Гарантируем строгое соответствие контракту Runner на этапе компиляции.
var _ container.Runner = (*Runner[*ServerOptions])(nil)

// NewRunner — фабричный конструктор HTTP-раннера фреймворка.
// Применяет пачку функциональных опций Fluent API и производит обязательную оборонительную валидацию (Guard Clauses).
func NewRunner[T ServerOptionsHolder](
	options ...RunnerOption[T],
) (*Runner[T], error) {
	opts := NewRunnerOptions[T]()
	for _, option := range options {
		option(opts)
	}
	if err := opts.Validate(); err != nil {
		return nil, errs.NewTlCommonError("NewRunner", "runner options validation failed", err)
	}

	res := &Runner[T]{
		opts:    opts,
		log:     logger.GetLogger(opts.Name),
		running: new(atomic.Bool),
	}
	res.running.Store(false)

	return res, nil
}

// Start осуществляет сборку и непосредственный запуск HTTP сетевого слушателя сокетов.
// ВНИМАНИЕ! Данный метод является блокирующим (блокирует горутину вызова бесконечным Event Loop сервера).
// Корректно обрабатывает каноничную ошибку закрытия сокета [http.ErrServerClosed].
func (r *Runner[T]) Start(ctx context.Context) error {
	r.log.Debugf("Runner.Start %s start", r.GetName())
	defer r.log.Debugf("Runner.Start %s finish", r.GetName())

	if !r.running.CompareAndSwap(false, true) {
		return nil
	}

	// Шаг 1: Потокобезопасная аллокация сервера через инжектированный провайдер
	srv, err := r.opts.ServerProvider(r.opts.ServerOptions)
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
	err = r.opts.ServerLauncher(r.server, r.opts.LaunchOptions)
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		r.running.Store(false)
		return errs.NewTlCommonError("Runner.Start", fmt.Sprintf("runner %s http server listen failed", r.GetName()), err)
	}

	return nil
}

// Stop инициирует процедуру каноничного мягкого гашения (Graceful Shutdown) веб-сервера.
// Вырезает ссылку на активный сервер, создает изолированный контекст с таймаутом ShutdownTimeout
// и плавно дожидается завершения обслуживания всех текущих сетевых HTTP-сессий клиентов.
//
//goland:noinspection DuplicatedCode
func (r *Runner[T]) Stop(stopCtx context.Context) error {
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

	shutdownCtx, shutdownCancel := context.WithTimeout(stopCtx, r.opts.ShutdownTimeout)
	defer shutdownCancel()

	done := make(chan error, 1)
	go func() {
		done <- srv.Shutdown(shutdownCtx)
	}()

	select {
	case err := <-done:
		if err != nil {
			r.log.Errorf("http server shutdown with error [%v]", err)
			return errs.NewTlCommonError("Runner.Stop", "http server shutdown with error", err)
		}
		r.log.Info("http server shutdown gracefully complete")
		return nil

	case <-shutdownCtx.Done():
		r.log.Warn("http server shutdown timed out (force close)")
		closeErr := srv.Close()
		return errs.NewTlCommonError("Runner.Stop", "http server shutdown timed out", errors.Join(shutdownCtx.Err(), closeErr))
	}
}

// GetName возвращает уникальное строковое наименование текущего экземпляра раннера.
func (r *Runner[T]) GetName() string {
	return r.opts.Name
}

// IsRunning возвращает текущий атомарный статус активности HTTP сокета (true — работает и принимает трафик).
func (r *Runner[T]) IsRunning() bool {
	return r.running.Load()
}
