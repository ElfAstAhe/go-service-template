package test

import (
	"context"
	"net/http"
	"testing"
	"time"

	http2 "github.com/ElfAstAhe/go-service-template/pkg/transport/http"
	mocks2 "github.com/ElfAstAhe/go-service-template/pkg/transport/http/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestHTTPRunner_Lifecycle(t *testing.T) {
	routerCalled := make(chan struct{})

	mockRouter := mocks2.NewMockRouter(t)
	mockRouter.On("GetRouter").Run(func(args mock.Arguments) {
		close(routerCalled)
	}).Return(http.NewServeMux()).Once()

	runner, err := http2.NewRunner[*http2.ServerOptions](
		http2.WithRunnerName[*http2.ServerOptions]("test-http-runner"),
		http2.WithRunnerServerOptions(
			http2.NewServerOptions,
			http2.WithServerAddress[*http2.ServerOptions]("127.0.0.1:0"), // Свободный порт
			http2.WithServerRouter[*http2.ServerOptions](mockRouter),
		),
		http2.WithRunnerLaunchOptions[*http2.ServerOptions](
			http2.WithLaunchAddressInfo("127.0.0.1:0"),
			http2.WithLaunchRunnerInfo("test-http-runner"),
		),
	)
	require.NoError(t, err)

	startErrCh := make(chan error, 1)
	// Запускаем в отдельной горутине, так как Start блокирует поток
	go func() {
		startErrCh <- runner.Start(context.Background())
	}()

	// Дожидаемся реального вызова GetRouter (к этому моменту IsRunning() уже true)
	select {
	case <-routerCalled:
	case <-time.After(time.Second):
		t.Fatal("GetRouter was not called during Start")
	}
	require.True(t, runner.IsRunning())

	// Останавливаем сервер
	err = runner.Stop(context.Background())
	require.NoError(t, err)
	assert.False(t, runner.IsRunning())

	// Дожидаемся завершения фоновой горутины Start и проверяем ошибку в основном потоке теста
	select {
	case startErr := <-startErrCh:
		require.NoError(t, startErr, "Start should return nil when server is closed gracefully")
	case <-time.After(time.Second):
		t.Fatal("Start goroutine did not exit after Stop")
	}
}

func TestHTTPRunner_Start_IgnoreClosedError(t *testing.T) {
	mockRouter := mocks2.NewMockRouter(t)
	mockRouter.On("GetRouter").Return(http.NewServeMux()).Once()

	runner, err := http2.NewRunner[*http2.ServerOptions](
		http2.WithRunnerName[*http2.ServerOptions]("test-http-runner-ignored"),
		http2.WithRunnerServerOptions(
			http2.NewServerOptions,
			http2.WithServerAddress[*http2.ServerOptions]("127.0.0.1:0"),
			http2.WithServerRouter[*http2.ServerOptions](mockRouter),
		),
		http2.WithRunnerServerLauncher[*http2.ServerOptions](func(s *http.Server, opts *http2.ServerLaunchOptions) error {
			return http.ErrServerClosed // Имитируем моментальный стоп
		}),
	)
	require.NoError(t, err)

	err = runner.Start(context.Background())
	assert.NoError(t, err, "Must ignore http.ErrServerClosed")
}
