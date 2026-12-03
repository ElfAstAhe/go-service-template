package config

import (
	"time"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
)

// Шаблоны CLI-флагов для настройки таймаутов жизненного цикла раннеров.
const (
	// TemplateFlagRunnerStopTimeout задаёт шаблон CLI-флага таймаута мягкой остановки консьюмеров или серверов.
	TemplateFlagRunnerStopTimeout string = "%s-stop-timeout"
	// TemplateFlagRunnerCloseTimeout задаёт шаблон CLI-флага таймаута освобождения внутренних сетевых ресурсов.
	TemplateFlagRunnerCloseTimeout string = "%s-close-timeout"
)

// Шаблоны ключей конфигурации для настройки таймаутов жизненного цикла раннеров.
const (
	// TemplateKeyRunnerStopTimeout задаёт шаблон ключа конфигурации таймаута мягкой остановки консьюмеров или серверов.
	TemplateKeyRunnerStopTimeout string = "%s.stop_timeout"
	// TemplateKeyRunnerCloseTimeout задаёт шаблон ключа конфигурации таймаута освобождения внутренних сетевых ресурсов.
	TemplateKeyRunnerCloseTimeout string = "%s.close_timeout"
)

// Значения по умолчанию для таймаутов жизненного цикла асинхронных раннеров (Runners).
const (
	// DefaultRunnerStopTimeout задаёт таймаут по умолчанию на остановку консьюмеров или серверов.
	DefaultRunnerStopTimeout time.Duration = 15 * time.Second
	// DefaultRunnerCloseTimeout задаёт таймаут по умолчанию на освобождение внутренних сетевых ресурсов.
	DefaultRunnerCloseTimeout time.Duration = 5 * time.Second
)

// RunnerConfig инкапсулирует конфигурационные параметры временных лимитов (таймаутов)
// для управления фазами остановки и очистки ресурсов исполняемых компонентов (Runners).
type RunnerConfig struct {
	// StopTimeout задаёт временной лимит на мягкую остановку приёма трафика или сообщений.
	StopTimeout time.Duration `mapstructure:"stop_timeout" json:"stop_timeout,omitempty" yaml:"stop_timeout,omitempty" toml:"stop_timeout,omitempty"`
	// CloseTimeout задаёт временной лимит на деаллокацию и закрытие внутренних пулов и сокетов.
	CloseTimeout time.Duration `mapstructure:"close_timeout" json:"close_timeout,omitempty" yaml:"close_timeout,omitempty" toml:"close_timeout,omitempty"`
}

// NewRunnerConfig создаёт экземпляр [RunnerConfig] с явно заданными параметрами.
func NewRunnerConfig(
	stopTimeout time.Duration,
	closeTimeout time.Duration,
) *RunnerConfig {
	return &RunnerConfig{
		StopTimeout:  stopTimeout,
		CloseTimeout: closeTimeout,
	}
}

// NewDefaultRunnerConfig создаёт экземпляр [RunnerConfig], заполненный значениями по умолчанию.
func NewDefaultRunnerConfig() *RunnerConfig {
	return NewRunnerConfig(
		DefaultRunnerStopTimeout,
		DefaultRunnerCloseTimeout,
	)
}

// Validate осуществляет семантическую проверку параметров раннера на этапе запуска сервиса.
// Предотвращает запуск исполняемых компонентов с некорректными или отрицательными таймаутами жизненного цикла.
func (brc *RunnerConfig) Validate() error {
	if brc.StopTimeout < 0 {
		return errs.NewConfigValidateError("runner", "stop_timeout", "must be equal or greater zero", nil)
	}
	if brc.CloseTimeout < 0 {
		return errs.NewConfigValidateError("runner", "close_timeout", "must be equal or greater zero", nil)
	}

	return nil
}

// DefaultRunnerSettingsBuilder регистрирует базовый набор ключей и CLI-флагов
// для конфигурации таймаутов раннеров с заданными префиксами.
func DefaultRunnerSettingsBuilder(keyPrefix, flagPrefix string) *SettingsBuilder {
	return NewSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeyRunnerStopTimeout, TemplateFlagRunnerStopTimeout, DefaultRunnerStopTimeout, "%s runner stop timeout").
		WithTemplated(TemplateKeyRunnerCloseTimeout, TemplateFlagRunnerCloseTimeout, DefaultRunnerCloseTimeout, "%s runner close timeout")
}

// FullRunnerSettingsBuilder регистрирует полный набор ключей и CLI-флагов
// для конфигурации таймаутов раннеров с заданными префиксами.
func FullRunnerSettingsBuilder(keyPrefix, flagPrefix string) *SettingsBuilder {
	return DefaultRunnerSettingsBuilder(keyPrefix, flagPrefix)
}
