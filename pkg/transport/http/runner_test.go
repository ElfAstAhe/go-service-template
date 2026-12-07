package http

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/ElfAstAhe/go-service-template/pkg/config/transport"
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

	conf := transport.NewDefaultHTTPConfig()
	conf.Address = "127.0.0.1:0" // Свободный порт

	runner, err := NewRunner(
		WithConfig(conf),
		WithRouter(mockRouter),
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

	runner, err := NewRunner(
		WithRouter(mockRouter),
		WithServerLauncher(func(s *http.Server, c *transport.HTTPConfig) error {
			return http.ErrServerClosed // Имитируем моментальный стоп
		}),
	)
	require.NoError(t, err)

	err = runner.Start(context.Background())
	assert.NoError(t, err, "Must ignore http.ErrServerClosed")
}
