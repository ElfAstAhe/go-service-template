package grpc

import (
	"context"
	"errors"
	"fmt"
	"net"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ElfAstAhe/go-service-template/pkg/config"
	"github.com/ElfAstAhe/go-service-template/pkg/config/transport"
	"github.com/ElfAstAhe/go-service-template/pkg/container"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/logger"
	"github.com/ElfAstAhe/go-service-template/pkg/transport/grpc/interceptors"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/recovery"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
)

// ServerProvider определяет сигнатуру функции-фабрики для сборки инстанса gRPC сервера.
type ServerProvider func(conf *transport.GRPCConfig) (*grpc.Server, error)

// ServiceRegister определяет сигнатуру функции привязки protobuf-сервисов к серверу gRPC.
type ServiceRegister func(server *grpc.Server) error

// ServerLauncher определяет сигнатуру функции запуска TCP-слушателя сетевого gRPC сокета.
type ServerLauncher func(server *grpc.Server, conf *transport.GRPCConfig) error

// Runner реализует интерфейс [container.Runner], координируя жизненный цикл gRPC-сервера.
// Инкапсулирует KeepAlive параметры, цепочки интерцепторов и логику Graceful Shutdown.
type Runner struct {
	name            string
	serverMu        sync.Mutex
	server          *grpc.Server
	conf            *transport.GRPCConfig
	running         *atomic.Bool
	serverProvider  ServerProvider
	serviceRegister ServiceRegister
	serverLauncher  ServerLauncher
	log             logger.Logger
	env             string
}

// Гарантируем компиляционную верификацию соответствия интерфейсу container.Runner.
var _ container.Runner = (*Runner)(nil)

// NewRunner — фабричный конструктор gRPC-раннера с защитной валидацией обязательных зависимостей.
func NewRunner(opts ...Option) (*Runner, error) {
	res := &Runner{
		name:    "default gRPC",
		conf:    transport.NewDefaultGRPCConfig(),
		running: new(atomic.Bool),
		env:     config.AppEnvProduction,
	}
	res.running.Store(false)

	for _, option := range opts {
		option(res)
	}

	if utils.IsNil(res.serviceRegister) {
		return nil, errs.NewTlCommonError("NewRunner", "service register function not applied", nil)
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

// Start осуществляет сборку, регистрацию сервисов и запуск gRPC сетевого слушателя сокетов.
// ВНИМАНИЕ! Данный метод является блокирующим. Игнорирует штатную ошибку [grpc.ErrServerStopped].
func (r *Runner) Start(ctx context.Context) error {
	r.log.Debugf("Runner.Start %s start", r.GetName())
	defer r.log.Debugf("Runner.Start %s finish", r.GetName())

	if !r.running.CompareAndSwap(false, true) {
		return nil
	}

	// Шаг 1: Сборка экземпляра gRPC-сервера
	srv, err := r.serverProvider(r.conf)
	if err != nil {
		r.running.Store(false)

		return errs.NewTlCommonError("Runner.Start", fmt.Sprintf("runner %s create gRPC server failed", r.GetName()), err)
	}

	// Шаг 2: Регистрация protobuf-сервисов до публикации ссылки r.server
	err = r.serviceRegister(srv)
	if err != nil {
		r.running.Store(false)

		return errs.NewTlCommonError("Runner.Start", fmt.Sprintf("runner %s register gRPC services failed", r.GetName()), err)
	}

	r.serverMu.Lock()
	// На случай, если Stop был вызван во время сборки сервера или регистрации сервисов
	if !r.running.Load() {
		r.serverMu.Unlock()
		return nil
	}
	r.server = srv
	r.serverMu.Unlock()

	// Шаг 3: Запуск сетевого слушателя
	err = r.serverLauncher(srv, r.conf)
	if err != nil && !errors.Is(err, grpc.ErrServerStopped) {
		r.running.Store(false)

		return errs.NewTlCommonError("Runner.Start", fmt.Sprintf("runner %s gRPC server listen failed", r.GetName()), err)
	}

	return nil
}

// Stop инициирует контролируемое мягкое гашение (Graceful Shutdown) gRPC сервера.
// Мониторит закрытие соединений в горутине, страхуя рантайм жестким сбросом srv.Stop() при таймауте.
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

	doneChan := make(chan struct{})
	go func() {
		defer close(doneChan)
		srv.GracefulStop()
	}()

	timer := time.NewTimer(r.conf.ShutdownTimeout)
	defer timer.Stop()

	select {
	case <-doneChan:
		r.log.Info("gRPC server shutdown gracefully complete")
	case <-stopCtx.Done():
		r.log.Info("gRPC server shutdown main application context timed out")
		srv.Stop()

		return errs.NewTlCommonError("Runner.Stop", "gRPC server shutdown main application context timed out (force close)", stopCtx.Err())
	case <-timer.C:
		r.log.Info("gRPC server shutdown gracefully timeout")
		srv.Stop()

		return errs.NewTlCommonError("Runner.Stop", "gRPC server shutdown timed out (force close)", nil)
	}

	return nil
}

// IsRunning возвращает текущий атомарный статус активности gRPC-сервера.
func (r *Runner) IsRunning() bool {
	return r.running.Load()
}

// GetName возвращает уникальное строковое наименование текущего экземпляра раннера.
func (r *Runner) GetName() string {
	return r.name
}

// defaultServerProvider — внутренний метод конфигурации KeepAlive параметров, трассировки и интерцепторов.
func (r *Runner) defaultServerProvider(conf *transport.GRPCConfig) (*grpc.Server, error) {
	kasp := keepalive.ServerParameters{
		MaxConnectionIdle:     conf.MaxConnIdle,
		MaxConnectionAge:      conf.MaxConnAge,
		MaxConnectionAgeGrace: conf.MaxConnAgeGrace,
		Time:                  conf.KeepAliveTime,
		Timeout:               conf.KeepAliveTimeout,
	}
	grpcPanicRecoveryHandler := func(p any) (err error) {
		r.log.Error("recovered from panic", "panic", p, "stack", debug.Stack())

		return status.Errorf(codes.Internal, "%s", p)
	}

	opts := []grpc.ServerOption{
		grpc.KeepaliveParams(kasp),
		grpc.ConnectionTimeout(conf.Timeout),
		grpc.StatsHandler(otelgrpc.NewServerHandler()),
		grpc.ChainUnaryInterceptor(
			interceptors.RequestIDExtractorUSInterceptor(
				interceptors.MDXRequestID,
				interceptors.MDXCorrelationID,
				interceptors.MDRequestID,
			),
			interceptors.TraceIDExtractorUSInterceptor(
				interceptors.MDXCloudTraceContext,
				interceptors.MDTraceParent,
				interceptors.MDXTraceID,
				interceptors.MDTraceID,
			),
			interceptors.NewDefaultRealIPExtractorUSInterceptor().UnaryServerInterceptor(),
			recovery.UnaryServerInterceptor(recovery.WithRecoveryHandler(grpcPanicRecoveryHandler)),
		),
		grpc.ChainStreamInterceptor(
			interceptors.RequestIDExtractorSSInterceptor(
				interceptors.MDXRequestID,
				interceptors.MDXCorrelationID,
				interceptors.MDRequestID,
			),
			interceptors.TraceIDExtractorSSInterceptor(
				interceptors.MDXCloudTraceContext,
				interceptors.MDTraceParent,
				interceptors.MDXTraceID,
				interceptors.MDTraceID,
			),
			recovery.StreamServerInterceptor(recovery.WithRecoveryHandler(grpcPanicRecoveryHandler)),
		),
	}

	srv := grpc.NewServer(opts...)

	if r.env != config.AppEnvProduction {
		reflection.Register(srv)
	}

	return srv, nil
}

// defaultServerLauncher — внутренний метод аллокации сетевого TCP-слушателя net.Listen и запуска сервера.
func (r *Runner) defaultServerLauncher(server *grpc.Server, conf *transport.GRPCConfig) error {
	r.log.Debugf("Runner.defaultServerLauncher %s start", r.GetName())
	defer r.log.Debugf("Runner.defaultServerLauncher %s finish", r.GetName())

	lis, err := net.Listen("tcp", conf.Address)
	if err != nil {
		return errs.NewTlCommonError("Runner.defaultServerLauncher", fmt.Sprintf("failed to listen %s", conf.Address), err)
	}

	r.log.Infof("Runner.defaultServerLauncher %s gRPC listen %s", r.GetName(), conf.Address)

	return server.Serve(lis)
}
