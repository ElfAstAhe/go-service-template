package grpc

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ElfAstAhe/go-service-template/pkg/config/transport"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
)

func TestGrpcRunner_Start_Success(t *testing.T) {
	conf := transport.NewDefaultGRPCConfig()
	conf.Address = ":0" // Автоматический порт

	// Потокобезопасный флаг вызова регистрации сервиса
	var regCalled atomic.Bool
	regFunc := func(srv *grpc.Server) error {
		regCalled.Store(true)
		return nil
	}

	runner, err := NewRunner(
		WithConfig(conf),
		WithServiceRegister(regFunc),
	)
	require.NoError(t, err)

	startErrCh := make(chan error, 1)
	// Запускаем в горутине, так как Serve блокирует поток
	go func() {
		startErrCh <- runner.Start(context.Background())
	}()

	// Дожидаемся вызова ServiceRegister (к этому моменту IsRunning() уже true)
	require.Eventually(t, regCalled.Load, time.Second, 10*time.Millisecond, "ServiceRegister must be called during Start")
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
		WithServiceRegister(func(s *grpc.Server) error { return nil }),
		WithServerLauncher(func(s *grpc.Server, c *transport.GRPCConfig) error {
			return grpc.ErrServerStopped // Имитируем остановку
		}),
	)
	require.NoError(t, err)

	// Эмулируем запуск. Должен вернуть nil, так как ошибка отфильтрована.
	err = runner.Start(context.Background())
	assert.NoError(t, err)
}
