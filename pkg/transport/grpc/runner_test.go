package grpc

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/test/bufconn"
)

func TestGrpcRunner_Start_Success(t *testing.T) {
	lis := bufconn.Listen(1024 * 1024)
	t.Cleanup(func() {
		_ = lis.Close()
	})

	// Потокобезопасный флаг вызова регистрации сервиса
	var regCalled atomic.Bool
	regFunc := func(srv *grpc.Server) error {
		regCalled.Store(true)
		return nil
	}

	runner, err := NewRunner(
		WithRunnerName("test-grpc-runner"),
		WithRunnerServerOptions(
			WithServerHealthCheck(true),
		),
		WithRunnerLaunchOptions(
			WithLaunchListener(lis),
			WithLaunchRunnerInfo("test-grpc-runner"),
		),
		WithRunnerServerProducer(ServerFactory),
		WithRunnerServiceRegistrar(regFunc),
		WithRunnerServerLauncher(LaunchServer),
	)
	require.NoError(t, err)

	startErrCh := make(chan error, 1)
	// Запускаем в горутине, так как Serve блокирует поток
	go func() {
		startErrCh <- runner.Start(context.Background())
	}()

	// Дожидаемся вызова ServiceRegistrar (к этому моменту IsRunning() уже true)
	require.Eventually(t, regCalled.Load, time.Second, 10*time.Millisecond, "ServiceRegistrar must be called during Start")
	assert.True(t, runner.IsRunning())

	// Останавливаем сервер и дожидаемся завершения горутины Start
	require.NoError(t, runner.Stop(context.Background()))
	assert.False(t, runner.IsRunning())

	select {
	case startErr := <-startErrCh:
		require.NoError(t, startErr)
	case <-time.After(time.Second):
		t.Fatal("Start goroutine did not exit after Stop")
	}
}

func TestGrpcRunner_Start_FilteredError(t *testing.T) {
	runner, err := NewRunner(
		WithRunnerName("test-grpc-runner-filtered"),
		WithRunnerLaunchOptions(
			WithLaunchNetwork("tcp"),
			WithLaunchAddress("127.0.0.1:0"),
		),
		WithRunnerServerProducer(ServerFactory),
		WithRunnerServiceRegistrar(func(s *grpc.Server) error { return nil }),
		WithRunnerServerLauncher(func(s *grpc.Server, opts *ServerLaunchOptions) error {
			return grpc.ErrServerStopped // Имитируем штатную остановку
		}),
	)
	require.NoError(t, err)

	// Эмулируем запуск. Должен вернуть nil, так как ошибка grpc.ErrServerStopped отфильтрована.
	err = runner.Start(context.Background())
	assert.NoError(t, err)
}
