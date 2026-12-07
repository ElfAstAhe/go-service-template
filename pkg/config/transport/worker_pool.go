package transport

import (
	"time"

	"github.com/ElfAstAhe/go-service-template/pkg/config"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
)

// Шаблоны CLI-флагов для настройки пула воркеров (WorkerPool).
const (
	// TemplateFlagPoolWorkerCount задаёт шаблон CLI-флага количества параллельных воркеров-обработчиков.
	TemplateFlagPoolWorkerCount string = "%s-worker-count"
	// TemplateFlagPoolDataCapacity задаёт шаблон CLI-флага буферной ёмкости внутреннего канала задач.
	TemplateFlagPoolDataCapacity string = "%s-data-capacity"
	// TemplateFlagPoolCompleteProcess задаёт шаблон CLI-флага завершения обработки накопившихся задач при остановке.
	TemplateFlagPoolCompleteProcess string = "%s-complete-process"
	// TemplateFlagPoolStopTimeout задаёт шаблон CLI-флага временного лимита на мягкое завершение обработки.
	TemplateFlagPoolStopTimeout string = "%s-stop-timeout"
)

// Шаблоны ключей конфигурации для настройки пула воркеров (WorkerPool).
const (
	// TemplateKeyPoolWorkerCount задаёт шаблон ключа конфигурации количества параллельных воркеров-обработчиков.
	TemplateKeyPoolWorkerCount string = "%s.worker_count"
	// TemplateKeyPoolDataCapacity задаёт шаблон ключа конфигурации буферной ёмкости внутреннего канала задач.
	TemplateKeyPoolDataCapacity string = "%s.data_capacity"
	// TemplateKeyPoolCompleteProcess задаёт шаблон ключа конфигурации завершения обработки накопившихся задач при остановке.
	TemplateKeyPoolCompleteProcess string = "%s.complete_process"
	// TemplateKeyPoolStopTimeout задаёт шаблон ключа конфигурации временного лимита на мягкое завершение обработки.
	TemplateKeyPoolStopTimeout string = "%s.stop_timeout"
)

// Значения по умолчанию для параметров пула воркеров (WorkerPool).
const (
	// DefaultPoolWorkerCount задаёт количество параллельных воркеров-обработчиков по умолчанию.
	DefaultPoolWorkerCount int = 2
	// DefaultPoolDataCapacity задаёт буферную ёмкость внутреннего канала задач по умолчанию.
	DefaultPoolDataCapacity int = 100
	// DefaultPoolCompleteProcess определяет, вычитывать ли буфер задач до конца при остановке пула.
	DefaultPoolCompleteProcess bool = true
	// DefaultPoolStopTimeout задаёт временной лимит по умолчанию на мягкое завершение обработки.
	DefaultPoolStopTimeout time.Duration = 5 * time.Second
)

// WorkerPoolConfig инкапсулирует конфигурационные параметры ёмкости и политик останова пула воркеров.
type WorkerPoolConfig struct {
	// WorkerCount задаёт количество параллельно запущенных горутин-обработчиков.
	WorkerCount int `mapstructure:"worker_count" json:"worker_count,omitempty" yaml:"worker_count,omitempty" toml:"worker_count,omitempty"`
	// DataCapacity задаёт буферную ёмкость внутреннего канала задач (Backpressure window).
	DataCapacity int `mapstructure:"data_capacity" json:"data_capacity,omitempty" yaml:"data_capacity,omitempty" toml:"data_capacity,omitempty"`
	// CompleteProcess определяет, вычитывать ли буфер до конца при закрытии канала (true) или останавливать пул немедленно (false).
	CompleteProcess bool `mapstructure:"complete_process" json:"complete_process,omitempty" yaml:"complete_process,omitempty" toml:"complete_process,omitempty"`
	// StopTimeout задаёт временной лимит (таймаут) на мягкое завершение обработки перед принудительным выходом.
	StopTimeout time.Duration `mapstructure:"stop_timeout" json:"stop_timeout,omitempty" yaml:"stop_timeout,omitempty" toml:"stop_timeout,omitempty"`
}

// NewWorkerPoolConfig создаёт экземпляр [WorkerPoolConfig] с явно заданными параметрами.
func NewWorkerPoolConfig(
	workerCount int,
	dataCapacity int,
	completeProcess bool,
	stopTimeout time.Duration,
) *WorkerPoolConfig {
	return &WorkerPoolConfig{
		WorkerCount:     workerCount,
		DataCapacity:    dataCapacity,
		CompleteProcess: completeProcess,
		StopTimeout:     stopTimeout,
	}
}

// NewDefaultWorkerPoolConfig создаёт экземпляр [WorkerPoolConfig], заполненный значениями по умолчанию.
func NewDefaultWorkerPoolConfig() *WorkerPoolConfig {
	return NewWorkerPoolConfig(
		DefaultPoolWorkerCount,
		DefaultPoolDataCapacity,
		DefaultPoolCompleteProcess,
		DefaultPoolStopTimeout,
	)
}

// Validate выполняет семантическую и математическую проверку параметров пула воркеров на этапе запуска сервиса.
func (wpc *WorkerPoolConfig) Validate() error {
	if wpc.WorkerCount <= 0 {
		return errs.NewConfigValidateError("worker pool", "worker_count", "must be greater than 0", nil)
	}
	if wpc.DataCapacity <= 0 {
		return errs.NewConfigValidateError("worker pool", "data_capacity", "must be greater than 0", nil)
	}
	if wpc.StopTimeout <= 0 {
		return errs.NewConfigValidateError("worker pool", "stop_timeout", "must be greater than 0", nil)
	}

	return nil
}

// DefaultWorkerPoolSettingsBuilder регистрирует базовый набор ключей и CLI-флагов
// для конфигурации пула воркеров с заданными префиксами.
func DefaultWorkerPoolSettingsBuilder(keyPrefix, flagPrefix string) *config.SettingsBuilder {
	return config.NewSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeyPoolWorkerCount, TemplateFlagPoolWorkerCount, DefaultPoolWorkerCount, "%s worker count").
		WithTemplated(TemplateKeyPoolDataCapacity, TemplateFlagPoolDataCapacity, DefaultPoolDataCapacity, "%s data capacity").
		WithTemplated(TemplateKeyPoolCompleteProcess, TemplateFlagPoolCompleteProcess, DefaultPoolCompleteProcess, "%s complete process").
		WithTemplated(TemplateKeyPoolStopTimeout, TemplateFlagPoolStopTimeout, DefaultPoolStopTimeout, "%s stop timeout")
}

// FullWorkerPoolSettingsBuilder регистрирует полный набор ключей и CLI-флагов
// для конфигурации пула воркеров с заданными префиксами.
func FullWorkerPoolSettingsBuilder(keyPrefix, flagPrefix string) *config.SettingsBuilder {
	return DefaultWorkerPoolSettingsBuilder(keyPrefix, flagPrefix)
}
