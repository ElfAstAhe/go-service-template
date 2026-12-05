package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// WorkerPoolTasksTotal — многомерный счетчик (Counter) задач, проходящих через пул воркеров.
	// Позволяет отслеживать интенсивность потока задач, отказы при переполнении очереди (rejected),
	// а также долю ошибок (failed) и паник (panicked) при выполнении.
	WorkerPoolTasksTotal *prometheus.CounterVec

	// WorkerPoolTaskDuration — многомерная гистограмма (Histogram) чистого времени выполнения задачи воркером.
	// Помогает вычислять перцентили (p95, p99) и выявлять деградацию фоновых обработчиков.
	WorkerPoolTaskDuration *prometheus.HistogramVec

	// WorkerPoolQueueWaitDuration — многомерная гистограмма (Histogram) времени ожидания задачи в очереди
	// с момента постановки (Submit) до начала выполнения воркером.
	// Главный индикатор нехватки воркеров или всплесков нагрузки (backpressure).
	WorkerPoolQueueWaitDuration *prometheus.HistogramVec

	// WorkerPoolWorkersActive — датчик (Gauge) количества воркеров, занятых выполнением задач прямо сейчас.
	WorkerPoolWorkersActive *prometheus.GaugeVec

	// WorkerPoolQueueSize — датчик (Gauge) текущего количества задач, ожидающих в буфере/очереди пула.
	WorkerPoolQueueSize *prometheus.GaugeVec
)

// InitWorkerPoolMetrics выполняет потокобезопасную инициализацию и регистрацию метрик пула воркеров.
// Метод вызывается один раз на этапе старта приложения внутри инфраструктурного контейнера (InfraContainer).
func InitWorkerPoolMetrics() {
	// Бакеты для фоновых задач шире, чем для синхронного HTTP: от 1мс до 60с
	bgTaskBuckets := []float64{0.001, 0.005, 0.01, 0.05, 0.1, 0.5, 1, 2.5, 5, 10, 30, 60}

	// Бакеты для времени ожидания в очереди: от 0.5мс до 10с
	queueWaitBuckets := []float64{0.0005, 0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10}

	// - pool: логическое имя пула воркеров (например, "email_pool", "outbox_pool")
	// - status: результат жизненного цикла задачи ("submitted", "rejected", "completed", "failed", "panicked")
	WorkerPoolTasksTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "worker_pool_tasks_total",
		Help: "Total number of tasks processed by worker pool broken down by pool name and status.",
	}, []string{"pool", "status"})

	WorkerPoolTaskDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "worker_pool_task_duration_seconds",
		Help:    "Duration of task execution in worker pool in seconds broken down by pool name.",
		Buckets: bgTaskBuckets,
	}, []string{"pool"})

	WorkerPoolQueueWaitDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "worker_pool_queue_wait_seconds",
		Help:    "Time a task spent waiting in the worker pool queue before execution in seconds.",
		Buckets: queueWaitBuckets,
	}, []string{"pool"})

	WorkerPoolWorkersActive = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "worker_pool_workers_active",
		Help: "Current number of active workers executing tasks in the pool.",
	}, []string{"pool"})

	WorkerPoolQueueSize = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "worker_pool_queue_size",
		Help: "Current number of tasks waiting in the worker pool queue.",
	}, []string{"pool"})
}
