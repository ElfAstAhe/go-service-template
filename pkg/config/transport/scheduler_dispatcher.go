package transport

import (
	"time"

	"github.com/ElfAstAhe/go-service-template/pkg/config"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// Шаблоны CLI-флагов для разграничения таймаутов остановки пула воркеров и планировщика диспетчера.
const (
	// TemplateFlagSchedulerDispatcherPoolStopTimeout задаёт шаблон CLI-флага таймаута остановки пула воркеров диспетчера.
	TemplateFlagSchedulerDispatcherPoolStopTimeout string = "%s-pool-stop-timeout"
	// TemplateFlagSchedulerDispatcherSchedulerStopTimeout задаёт шаблон CLI-флага таймаута остановки планировщика диспетчера.
	TemplateFlagSchedulerDispatcherSchedulerStopTimeout string = "%s-scheduler-stop-timeout"
)

// Значения по умолчанию для диспетчера задач по расписанию (SchedulerDispatcher).
const (
	// DefaultSchedulerDispatcherWorkerCount задаёт количество воркеров-обработчиков по умолчанию.
	DefaultSchedulerDispatcherWorkerCount int = 2
	// DefaultSchedulerDispatcherDataCapacity задаёт ёмкость внутреннего фонового буфера задач по умолчанию.
	DefaultSchedulerDispatcherDataCapacity int = 100
	// DefaultSchedulerDispatcherCompleteProcess определяет, завершать ли обработку накопившихся задач при остановке.
	DefaultSchedulerDispatcherCompleteProcess bool = true
	// DefaultSchedulerDispatcherStartInterval задаёт первичную задержку (холодное смещение) перед первым тиком таймера.
	DefaultSchedulerDispatcherStartInterval time.Duration = time.Second
	// DefaultSchedulerDispatcherScheduleInterval задаёт фиксированный интервал периодического повторения задач (период).
	DefaultSchedulerDispatcherScheduleInterval time.Duration = 5 * time.Second
	// DefaultSchedulerDispatcherStopTimeout задаёт временной лимит (таймаут) на мягкое завершение работы воркеров и планировщика.
	DefaultSchedulerDispatcherStopTimeout time.Duration = 5 * time.Second
)

// SchedulerDispatcherConfig объединяет конфигурацию пула воркеров и планировщика расписания
// для диспетчера фоновых периодических задач.
type SchedulerDispatcherConfig struct {
	// Pool содержит параметры пула воркеров, выполняющих задачи.
	Pool *WorkerPoolConfig `mapstructure:"pool" json:"pool,omitempty" yaml:"pool,omitempty" toml:"pool,omitempty"`
	// Scheduler содержит параметры таймера и интервалов запуска задач.
	Scheduler *SchedulerConfig `mapstructure:"scheduler" json:"scheduler,omitempty" yaml:"scheduler,omitempty" toml:"scheduler,omitempty"`
}

// NewSchedulerDispatcherConfig создаёт экземпляр [SchedulerDispatcherConfig] с явно заданными конфигурациями пула и планировщика.
func NewSchedulerDispatcherConfig(
	pool *WorkerPoolConfig,
	scheduler *SchedulerConfig,
) *SchedulerDispatcherConfig {
	return &SchedulerDispatcherConfig{
		Pool:      pool,
		Scheduler: scheduler,
	}
}

// NewDefaultSchedulerDispatcherConfig создаёт экземпляр [SchedulerDispatcherConfig], заполненный значениями по умолчанию.
func NewDefaultSchedulerDispatcherConfig() *SchedulerDispatcherConfig {
	return NewSchedulerDispatcherConfig(
		NewWorkerPoolConfig(
			DefaultSchedulerDispatcherWorkerCount,
			DefaultSchedulerDispatcherDataCapacity,
			DefaultSchedulerDispatcherCompleteProcess,
			DefaultSchedulerDispatcherStopTimeout,
		),
		NewSchedulerConfig(
			DefaultSchedulerDispatcherStartInterval,
			DefaultSchedulerDispatcherScheduleInterval,
			DefaultSchedulerDispatcherStopTimeout,
		),
	)
}

// Validate проверяет наличие и корректность конфигураций пула воркеров и планировщика диспетчера.
func (sdc *SchedulerDispatcherConfig) Validate() error {
	if utils.IsNil(sdc.Pool) {
		return errs.NewConfigValidateError("scheduler dispatcher", "pool", "is required", nil)
	}
	if utils.IsNil(sdc.Scheduler) {
		return errs.NewConfigValidateError("scheduler dispatcher", "scheduler", "is required", nil)
	}
	if err := sdc.Pool.Validate(); err != nil {
		return errs.NewConfigValidateError("scheduler dispatcher", "pool", "validation failed", err)
	}
	if err := sdc.Scheduler.Validate(); err != nil {
		return errs.NewConfigValidateError("scheduler dispatcher", "scheduler", "validation failed", err)
	}

	return nil
}

// DefaultSchedulerDispatcherSettingsBuilder регистрирует базовый набор ключей и CLI-флагов
// для конфигурации диспетчера задач (пула воркеров и планировщика) с заданными префиксами.
func DefaultSchedulerDispatcherSettingsBuilder(keyPrefix, flagPrefix string) *config.SettingsBuilder {
	return config.NewSettingsBuilder(keyPrefix, flagPrefix).
		WithSubBuilder(config.NewSettingsBuilder("pool", "").
			WithTemplated(TemplateKeyPoolWorkerCount, TemplateFlagPoolWorkerCount, DefaultSchedulerDispatcherWorkerCount, "%s worker count").
			WithTemplated(TemplateKeyPoolDataCapacity, TemplateFlagPoolDataCapacity, DefaultSchedulerDispatcherDataCapacity, "%s data capacity").
			WithTemplated(TemplateKeyPoolCompleteProcess, TemplateFlagPoolCompleteProcess, DefaultSchedulerDispatcherCompleteProcess, "%s complete processing").
			WithTemplated(TemplateKeyPoolStopTimeout, TemplateFlagSchedulerDispatcherPoolStopTimeout, DefaultSchedulerDispatcherStopTimeout, "%s stop timeout")).
		WithSubBuilder(config.NewSettingsBuilder("scheduler", "").
			WithTemplated(TemplateKeySchedulerStartInterval, TemplateFlagSchedulerStartInterval, DefaultSchedulerDispatcherStartInterval, "%s start interval").
			WithTemplated(TemplateKeySchedulerScheduleInterval, TemplateFlagSchedulerScheduleInterval, DefaultSchedulerDispatcherScheduleInterval, "%s schedule interval").
			WithTemplated(TemplateKeySchedulerStopTimeout, TemplateFlagSchedulerDispatcherSchedulerStopTimeout, DefaultSchedulerDispatcherStopTimeout, "%s stop timeout"))
}

// FullSchedulerDispatcherSettingsBuilder регистрирует полный набор ключей и CLI-флагов
// для конфигурации диспетчера задач с заданными префиксами.
func FullSchedulerDispatcherSettingsBuilder(keyPrefix, flagPrefix string) *config.SettingsBuilder {
	return DefaultSchedulerDispatcherSettingsBuilder(keyPrefix, flagPrefix)
}
