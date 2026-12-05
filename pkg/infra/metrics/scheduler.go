package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// SchedulerJobsTotal — многомерный счетчик (Counter) запусков периодических задач планировщика.
	// Позволяет отслеживать частоту срабатывания джоб, пропуски тиков при наложении (skipped),
	// а также ошибки (error) и паники (panicked).
	SchedulerJobsTotal *prometheus.CounterVec

	// SchedulerJobDuration — многомерная гистограмма (Histogram) времени выполнения периодической задачи.
	// Помогает контролировать, что время работы джобы не превышает интервал её запуска.
	SchedulerJobDuration *prometheus.HistogramVec

	// SchedulerJobLastSuccessTimestamp — датчик (Gauge) Unix-времени (в секундах) последнего успешного
	// завершения задачи. Используется для алертов на "зависший" или переставший срабатывать планировщик.
	SchedulerJobLastSuccessTimestamp *prometheus.GaugeVec

	// SchedulerDispatchedTasksTotal — многомерный счетчик (Counter) задач, обработанных диспетчером (SchedulerDispatcher).
	// Позволяет отслеживать объем вычитанных и отправленных в пул задач (dispatched),
	// отброшенных при переполнении (dropped) и ошибок чтения источника (error).
	SchedulerDispatchedTasksTotal *prometheus.CounterVec

	// SchedulerDispatchBatchSize — многомерная гистограмма (Histogram) размера батча задач,
	// забираемого диспетчером за один тик/итерацию. Помогает тюнить размер выборки и частоту опроса.
	SchedulerDispatchBatchSize *prometheus.HistogramVec
)

// InitSchedulerMetrics выполняет потокобезопасную инициализацию и регистрацию метрик планировщика (Scheduler)
// и диспетчера задач (SchedulerDispatcher).
// Метод вызывается один раз на этапе старта приложения внутри инфраструктурного контейнера (InfraContainer).
func InitSchedulerMetrics() {
	// Бакеты для периодических джоб: от быстрых проверок (10мс) до тяжелых фоновых проходов (5 минут)
	jobBuckets := []float64{0.01, 0.05, 0.1, 0.5, 1, 2.5, 5, 10, 30, 60, 120, 300}

	// Бакеты для размера батча диспетчера: от 1 до 1000 задач за тик
	batchBuckets := []float64{1, 5, 10, 25, 50, 100, 250, 500, 1000}

	// --- Метрики Scheduler ---

	// - scheduler: логическое имя экземпляра планировщика (например, "periodic_scheduler")
	// - job: имя периодической задачи (например, "cleanup_expired_tokens", "sync_rates")
	// - status: исход выполнения ("success", "error", "skipped", "panicked")
	SchedulerJobsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "scheduler_jobs_total",
		Help: "Total number of scheduled job executions broken down by scheduler, job name and status.",
	}, []string{"scheduler", "job", "status"})

	SchedulerJobDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "scheduler_job_duration_seconds",
		Help:    "Duration of scheduled job execution in seconds broken down by scheduler and job name.",
		Buckets: jobBuckets,
	}, []string{"scheduler", "job"})

	SchedulerJobLastSuccessTimestamp = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "scheduler_job_last_success_timestamp_seconds",
		Help: "Unix timestamp in seconds of the last successful execution of a scheduled job.",
	}, []string{"scheduler", "job"})

	// --- Метрики SchedulerDispatcher ---

	// - dispatcher: логическое имя диспетчера (например, "outbox_dispatcher")
	// - status: результат диспетчеризации задачи ("dispatched", "dropped", "error")
	SchedulerDispatchedTasksTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "scheduler_dispatched_tasks_total",
		Help: "Total number of tasks processed by scheduler dispatcher broken down by dispatcher name and status.",
	}, []string{"dispatcher", "status"})

	SchedulerDispatchBatchSize = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "scheduler_dispatch_batch_size",
		Help:    "Number of tasks fetched and dispatched in a single dispatcher tick.",
		Buckets: batchBuckets,
	}, []string{"dispatcher"})
}
