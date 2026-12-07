package transport

import (
	"time"

	"github.com/ElfAstAhe/go-service-template/pkg/config"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
)

// Шаблоны CLI-флагов для настройки параметров планировщика задач (Scheduler).
const (
	// TemplateFlagSchedulerStartInterval задаёт шаблон CLI-флага первичной задержки (холодного смещения) перед самым первым тиком таймера.
	TemplateFlagSchedulerStartInterval string = "%s-start-interval"
	// TemplateFlagSchedulerScheduleInterval задаёт шаблон CLI-флага фиксированного интервала периодического повторения задач (периода).
	TemplateFlagSchedulerScheduleInterval string = "%s-schedule-interval"
	// TemplateFlagSchedulerStopTimeout задаёт шаблон CLI-флага временного лимита (таймаута) на мягкое завершение активной итерации обработчика.
	TemplateFlagSchedulerStopTimeout string = "%s-stop-timeout"
)

// Шаблоны ключей конфигурации для настройки параметров планировщика задач (Scheduler).
const (
	// TemplateKeySchedulerStartInterval задаёт шаблон ключа конфигурации первичной задержки (холодного смещения) перед самым первым тиком таймера.
	TemplateKeySchedulerStartInterval string = "%s.start_interval"
	// TemplateKeySchedulerScheduleInterval задаёт шаблон ключа конфигурации фиксированного интервала периодического повторения задач (периода).
	TemplateKeySchedulerScheduleInterval string = "%s.schedule_interval"
	// TemplateKeySchedulerStopTimeout задаёт шаблон ключа конфигурации временного лимита (таймаута) на мягкое завершение активной итерации обработчика.
	TemplateKeySchedulerStopTimeout string = "%s.stop_timeout"
)

// Значения по умолчанию для параметров планировщика задач (Scheduler).
const (
	// DefaultSchedulerStartInterval задаёт первичную задержку (холодное смещение) по умолчанию перед самым первым тиком таймера.
	DefaultSchedulerStartInterval time.Duration = time.Second
	// DefaultSchedulerScheduleInterval задаёт фиксированный интервал периодического повторения задач по умолчанию.
	DefaultSchedulerScheduleInterval time.Duration = 5 * time.Second
	// DefaultSchedulerStopTimeout задаёт временной лимит по умолчанию на мягкое завершение активной итерации обработчика.
	DefaultSchedulerStopTimeout time.Duration = 5 * time.Second
)

// SchedulerConfig инкапсулирует конфигурационные параметры интервалов запуска фоновых задач по расписанию.
type SchedulerConfig struct {
	// StartInterval задаёт первичную задержку (холодное смещение) перед самым первым тиком таймера.
	StartInterval time.Duration `mapstructure:"start_interval" json:"start_interval,omitempty" yaml:"start_interval,omitempty" toml:"start_interval,omitempty"`
	// ScheduleInterval задаёт фиксированный интервал периодического повторения задач (период).
	ScheduleInterval time.Duration `mapstructure:"schedule_interval" json:"schedule_interval,omitempty" yaml:"schedule_interval,omitempty" toml:"schedule_interval,omitempty"`
	// StopTimeout задаёт временной лимит (таймаут) на мягкое завершение активной итерации обработчика.
	StopTimeout time.Duration `mapstructure:"stop_timeout" json:"stop_timeout,omitempty" yaml:"stop_timeout,omitempty" toml:"stop_timeout,omitempty"`
}

// NewSchedulerConfig создаёт экземпляр [SchedulerConfig] с явно заданными параметрами.
func NewSchedulerConfig(
	startInterval time.Duration,
	scheduleInterval time.Duration,
	stopTimeout time.Duration,
) *SchedulerConfig {
	return &SchedulerConfig{
		StartInterval:    startInterval,
		ScheduleInterval: scheduleInterval,
		StopTimeout:      stopTimeout,
	}
}

// NewDefaultSchedulerConfig создаёт экземпляр [SchedulerConfig], заполненный значениями по умолчанию.
func NewDefaultSchedulerConfig() *SchedulerConfig {
	return NewSchedulerConfig(
		DefaultSchedulerStartInterval,
		DefaultSchedulerScheduleInterval,
		DefaultSchedulerStopTimeout,
	)
}

// Validate выполняет семантическую и математическую проверку параметров планировщика на этапе запуска сервиса.
func (sc *SchedulerConfig) Validate() error {
	if sc.StartInterval < 0 {
		return errs.NewConfigValidateError("scheduler", "start_interval", "start interval must be greater or equal 0", nil)
	}
	if sc.ScheduleInterval <= 0 {
		return errs.NewConfigValidateError("scheduler", "schedule_interval", "schedule interval must be greater than 0", nil)
	}
	if sc.StopTimeout <= 0 {
		return errs.NewConfigValidateError("scheduler", "stop_timeout", "stop timeout must be greater than 0", nil)
	}

	return nil
}

// DefaultSchedulerSettingsBuilder регистрирует базовый набор ключей и CLI-флагов
// для конфигурации планировщика задач с заданными префиксами.
func DefaultSchedulerSettingsBuilder(keyPrefix, flagPrefix string) *config.SettingsBuilder {
	return config.NewSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeySchedulerStartInterval, TemplateFlagSchedulerStartInterval, DefaultSchedulerStartInterval, "%s start interval").
		WithTemplated(TemplateKeySchedulerScheduleInterval, TemplateFlagSchedulerScheduleInterval, DefaultSchedulerScheduleInterval, "%s schedule interval").
		WithTemplated(TemplateKeySchedulerStopTimeout, TemplateFlagSchedulerStopTimeout, DefaultSchedulerStopTimeout, "%s stop timeout")
}

// FullSchedulerSettingsBuilder регистрирует полный набор ключей и CLI-флагов
// для конфигурации планировщика задач с заданными префиксами.
func FullSchedulerSettingsBuilder(keyPrefix, flagPrefix string) *config.SettingsBuilder {
	return DefaultSchedulerSettingsBuilder(keyPrefix, flagPrefix)
}
