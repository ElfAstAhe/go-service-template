package config

import (
	"time"

	pkgconf "github.com/ElfAstAhe/go-service-template/pkg/config"
	"github.com/ElfAstAhe/go-service-template/pkg/config/transport"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
)

// Шаблоны CLI-флагов для настройки фонового обработчика очистки устаревших записей (TailCutter).
const (
	// TemplateFlagTailCutterTailLimit задаёт шаблон CLI-флага максимального количества записей, обрабатываемых за одну итерацию.
	TemplateFlagTailCutterTailLimit string = "%s-tail-limit"
	// TemplateFlagTailCutterTailInterval задаёт шаблон CLI-флага возраста записей (TTL), старше которого они подлежат очистке.
	TemplateFlagTailCutterTailInterval string = "%s-tail-interval"
	// TemplateFlagTailCutterTailCut задаёт шаблон CLI-флага включения или отключения очистки устаревших записей.
	TemplateFlagTailCutterTailCut string = "%s-tail-cut"
)

// Шаблоны ключей конфигурации для настройки фонового обработчика очистки устаревших записей (TailCutter).
const (
	// TemplateKeyTailCutterTailLimit задаёт шаблон ключа конфигурации максимального количества записей за одну итерацию.
	TemplateKeyTailCutterTailLimit string = "%s.tail_limit"
	// TemplateKeyTailCutterTailInterval задаёт шаблон ключа конфигурации возраста записей (TTL), старше которого они подлежат очистке.
	TemplateKeyTailCutterTailInterval string = "%s.tail_interval"
	// TemplateKeyTailCutterTailCut задаёт шаблон ключа конфигурации включения или отключения очистки устаревших записей.
	TemplateKeyTailCutterTailCut string = "%s.tail_cut"
)

// Значения по умолчанию для фонового обработчика очистки устаревших записей (TailCutter).
const (
	// DefaultTailCutterStartInterval задаёт первичную задержку по умолчанию перед первым запуском планировщика очистки.
	DefaultTailCutterStartInterval time.Duration = 5 * time.Second
	// DefaultTailCutterScheduleInterval задаёт интервал периодического запуска задачи очистки по умолчанию.
	DefaultTailCutterScheduleInterval time.Duration = 1 * time.Minute
	// DefaultTailCutterWorkerCount задаёт количество параллельных воркеров-обработчиков по умолчанию.
	DefaultTailCutterWorkerCount int = 2
	// DefaultTailCutterDataCapacity задаёт буферную ёмкость внутреннего канала задач очистки по умолчанию.
	DefaultTailCutterDataCapacity int = 128
	// DefaultTailCutterCompleteProcessing определяет, вычитывать ли буфер задач очистки до конца при остановке.
	DefaultTailCutterCompleteProcessing bool = false
	// DefaultTailCutterStopTimeout задаёт временной лимит по умолчанию на мягкое завершение работы диспетчера очистки.
	DefaultTailCutterStopTimeout time.Duration = 15 * time.Second
	// DefaultTailCutterTailLimit задаёт максимальное количество записей за одну итерацию очистки по умолчанию.
	DefaultTailCutterTailLimit int = 100
	// DefaultTailCutterTailInterval задаёт порог возраста записей (TTL) по умолчанию (182 дня).
	DefaultTailCutterTailInterval time.Duration = 182 * 24 * time.Hour
	// DefaultTailCutterTailCut определяет, включена ли очистка устаревших записей по умолчанию.
	DefaultTailCutterTailCut bool = true
)

// TailCutterConfig определяет конфигурацию фонового обработчика очистки устаревших записей (TailCutter).
type TailCutterConfig struct {
	// Dispatcher содержит настройки пула воркеров и планировщика периодического запуска.
	Dispatcher *transport.SchedulerDispatcherConfig `mapstructure:"dispatcher" json:"dispatcher,omitempty" yaml:"dispatcher,omitempty" toml:"dispatcher,omitempty"`
	// TailLimit задаёт максимальное количество записей, обрабатываемых за одну итерацию.
	TailLimit int `mapstructure:"tail_limit" json:"tail_limit,omitempty" yaml:"tail_limit,omitempty" toml:"tail_limit,omitempty"`
	// TailInterval задаёт возраст записей (TTL), старше которого они подлежат очистке.
	TailInterval time.Duration `mapstructure:"tail_interval" json:"tail_interval,omitempty" yaml:"tail_interval,omitempty" toml:"tail_interval,omitempty"`
	// TailCut включает или отключает выполнение очистки устаревших записей.
	TailCut bool `mapstructure:"tail_cut" json:"tail_cut,omitempty" yaml:"tail_cut,omitempty" toml:"tail_cut,omitempty"`
}

// NewTailCutterConfig создаёт экземпляр [TailCutterConfig] с явно заданными параметрами.
func NewTailCutterConfig(
	dispatcher *transport.SchedulerDispatcherConfig,
	tailLimit int,
	tailInterval time.Duration,
	tailCut bool,
) *TailCutterConfig {
	return &TailCutterConfig{
		Dispatcher:   dispatcher,
		TailLimit:    tailLimit,
		TailInterval: tailInterval,
		TailCut:      tailCut,
	}
}

// NewDefaultTailCutterConfig создаёт экземпляр [TailCutterConfig], заполненный значениями по умолчанию.
func NewDefaultTailCutterConfig() *TailCutterConfig {
	return NewTailCutterConfig(
		transport.NewSchedulerDispatcherConfig(
			transport.NewWorkerPoolConfig(
				DefaultTailCutterWorkerCount,
				DefaultTailCutterDataCapacity,
				DefaultTailCutterCompleteProcessing,
				DefaultTailCutterStopTimeout,
			),
			transport.NewSchedulerConfig(
				DefaultTailCutterStartInterval,
				DefaultTailCutterScheduleInterval,
				DefaultTailCutterStopTimeout,
			),
		),
		DefaultTailCutterTailLimit,
		DefaultTailCutterTailInterval,
		DefaultTailCutterTailCut,
	)
}

// Validate проверяет корректность параметров диспетчера и порогов очистки устаревших записей.
func (tcc *TailCutterConfig) Validate() error {
	if err := tcc.Dispatcher.Validate(); err != nil {
		return errs.NewConfigValidateError("tail cutter", "dispatcher", "validation failed", err)
	}
	if tcc.TailLimit <= 0 {
		return errs.NewConfigValidateError("tail cutter", "tail_limit", "must be greater than 0", nil)
	}
	if tcc.TailInterval <= 0 {
		return errs.NewConfigValidateError("tail cutter", "tail_interval", "must be greater than 0", nil)
	}

	return nil
}

// DefaultTailCutterSettingsBuilder регистрирует базовый набор ключей и CLI-флагов
// для конфигурации обработчика устаревших записей с заданными префиксами.
func DefaultTailCutterSettingsBuilder(keyPrefix, flagPrefix string) *pkgconf.SettingsBuilder {
	return pkgconf.NewSettingsBuilder(keyPrefix, flagPrefix).
		WithSubBuilder(pkgconf.NewSettingsBuilder("dispatcher", "").
			WithSubBuilder(pkgconf.NewSettingsBuilder("pool", "").
				WithTemplated(transport.TemplateKeyPoolWorkerCount, transport.TemplateFlagPoolWorkerCount, DefaultTailCutterWorkerCount, "%s worker count").
				WithTemplated(transport.TemplateKeyPoolDataCapacity, transport.TemplateFlagPoolDataCapacity, DefaultTailCutterDataCapacity, "%s data capacity").
				WithTemplated(transport.TemplateKeyPoolCompleteProcess, transport.TemplateFlagPoolCompleteProcess, DefaultTailCutterCompleteProcessing, "%s complete process").
				WithTemplated(transport.TemplateKeyPoolStopTimeout, transport.TemplateFlagSchedulerDispatcherPoolStopTimeout, DefaultTailCutterStopTimeout, "%s stop timeout")).
			WithSubBuilder(pkgconf.NewSettingsBuilder("scheduler", "").
				WithTemplated(transport.TemplateKeySchedulerStartInterval, transport.TemplateFlagSchedulerStartInterval, DefaultTailCutterStartInterval, "%s start interval").
				WithTemplated(transport.TemplateKeySchedulerScheduleInterval, transport.TemplateFlagSchedulerScheduleInterval, DefaultTailCutterScheduleInterval, "%s schedule interval").
				WithTemplated(transport.TemplateKeySchedulerStopTimeout, transport.TemplateFlagSchedulerDispatcherSchedulerStopTimeout, DefaultTailCutterStopTimeout, "%s stop timeout"))).
		WithTemplated(TemplateKeyTailCutterTailLimit, TemplateFlagTailCutterTailLimit, DefaultTailCutterTailLimit, "%s tail limit").
		WithTemplated(TemplateKeyTailCutterTailInterval, TemplateFlagTailCutterTailInterval, DefaultTailCutterTailInterval, "%s tail interval").
		WithTemplated(TemplateKeyTailCutterTailCut, TemplateFlagTailCutterTailCut, DefaultTailCutterTailCut, "%s tail cut")
}

// FullTailCutterSettingsBuilder регистрирует полный набор ключей и CLI-флагов
// для конфигурации обработчика устаревших записей с заданными префиксами.
func FullTailCutterSettingsBuilder(keyPrefix, flagPrefix string) *pkgconf.SettingsBuilder {
	return DefaultTailCutterSettingsBuilder(keyPrefix, flagPrefix)
}
