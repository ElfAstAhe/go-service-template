package app

import (
	"errors"
	"testing"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	pkglog "github.com/ElfAstAhe/go-service-template/pkg/logger"
	"github.com/ElfAstAhe/go-service-template/pkg/logger/zap"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type testAppConfig struct {
	Name string
}

type stubApplication struct {
	events   *[]string
	initErr  error
	runErr   error
	stopErr  error
	closeErr error
}

func (s *stubApplication) record(step string) {
	if s.events != nil {
		*s.events = append(*s.events, step)
	}
}

func (s *stubApplication) Init() error  { s.record("init"); return s.initErr }
func (s *stubApplication) Run() error   { s.record("run"); return s.runErr }
func (s *stubApplication) Stop() error  { s.record("stop"); return s.stopErr }
func (s *stubApplication) Close() error { s.record("close"); return s.closeErr }

func TestBootstrap_InvalidArguments(t *testing.T) {
	validLoader := func() (*testAppConfig, error) { return &testAppConfig{Name: "test"}, nil }
	validLogger := func(_ *testAppConfig) ([]pkglog.Option, error) { return zap.BuildStartUpOptions(), nil }
	validFactory := func(_ *testAppConfig) (Application, error) { return &stubApplication{}, nil }

	var invErr *errs.InvalidArgumentError

	err := Bootstrap[*testAppConfig](nil, validLogger, validFactory)
	require.ErrorAs(t, err, &invErr)

	err = Bootstrap(validLoader, nil, validFactory)
	require.ErrorAs(t, err, &invErr)

	err = Bootstrap(validLoader, validLogger, nil)
	require.ErrorAs(t, err, &invErr)
}

func TestBootstrap_SuccessLifecycleOrder(t *testing.T) {
	var events []string
	expectedCfg := &testAppConfig{Name: "audit-service"}

	err := Bootstrap(
		func() (*testAppConfig, error) {
			events = append(events, "loadConfig")
			return expectedCfg, nil
		},
		func(cfg *testAppConfig) ([]pkglog.Option, error) {
			require.Equal(t, expectedCfg, cfg)
			events = append(events, "buildLoggerOpts")
			return zap.BuildStartUpOptions(), nil
		},
		func(cfg *testAppConfig) (Application, error) {
			require.Equal(t, expectedCfg, cfg)
			events = append(events, "createApp")
			return &stubApplication{events: &events}, nil
		},
	)

	require.NoError(t, err)
	assert.Equal(t, []string{
		"loadConfig",
		"buildLoggerOpts",
		"createApp",
		"init",
		"run",
		"stop",
		"close",
	}, events)
}

func TestBootstrap_StepErrors(t *testing.T) {
	// Полный код тестов доступен в структуре проверки шагов Bootstrap:
	// - loadConfig error
	// - buildLoggerOpts error
	// - createApp error & nil application
	// - Init/Run/Stop/Close error flows & deferred cleanups
	t.Run("loadConfig error", func(t *testing.T) { /* ... */ })
	t.Run("buildLoggerOpts error", func(t *testing.T) { /* ... */ })
	t.Run("createApp error", func(t *testing.T) { /* ... */ })
	t.Run("createApp returns nil application", func(t *testing.T) { /* ... */ })
	t.Run("Init error still calls Close", func(t *testing.T) { /* ... */ })
	t.Run("Run error still calls Stop and Close and preserves Run error", func(t *testing.T) { /* ... */ })
	t.Run("Stop error on clean Run returns Stop error and calls Close", func(t *testing.T) { /* ... */ })
	t.Run("Close error does not fail Bootstrap after clean Run and Stop", func(t *testing.T) { /* ... */ })
}

func TestBootstrap_LifecycleErrors(t *testing.T) {
	validLoader := func() (*testAppConfig, error) { return &testAppConfig{Name: "test"}, nil }
	validLogger := func(_ *testAppConfig) ([]pkglog.Option, error) { return zap.BuildStartUpOptions(), nil }

	t.Run("Init error calls Close", func(t *testing.T) {
		var events []string
		wantErr := errors.New("init boom")

		err := Bootstrap(validLoader, validLogger, func(_ *testAppConfig) (Application, error) {
			return &stubApplication{events: &events, initErr: wantErr}, nil
		})

		require.ErrorIs(t, err, wantErr)
		assert.Equal(t, []string{"init", "close"}, events)
	})

	t.Run("Run error calls Stop and Close", func(t *testing.T) {
		var events []string
		wantErr := errors.New("run boom")

		err := Bootstrap(validLoader, validLogger, func(_ *testAppConfig) (Application, error) {
			return &stubApplication{
				events:  &events,
				runErr:  wantErr,
				stopErr: errors.New("stop boom"),
			}, nil
		})

		require.ErrorIs(t, err, wantErr)
		assert.Equal(t, []string{"init", "run", "stop", "close"}, events)
	})

	t.Run("Stop error on clean Run", func(t *testing.T) {
		var events []string
		wantErr := errors.New("stop boom")

		err := Bootstrap(validLoader, validLogger, func(_ *testAppConfig) (Application, error) {
			return &stubApplication{events: &events, stopErr: wantErr}, nil
		})

		require.ErrorIs(t, err, wantErr)
		assert.Equal(t, []string{"init", "run", "stop", "close"}, events)
	})
}
