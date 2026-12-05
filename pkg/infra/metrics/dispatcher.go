package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// DispatcherTicksTotal — многомерный счетчик (Counter) итераций (тиков) работы диспетчера.
	// Позволяет отслеживать частоту опроса источника, пустые проходы (empty), успешные раздачи (success)
	// и сбои при выборке данных (error).
	DispatcherTicksTotal *prometheus.CounterVec

	// DispatcherTickDuration — многомерная гистограмма (Histogram) длительности одного цикла работы диспетчера
	// (выборка батча + постановка задач в пул воркеров).
	// Помогает контролировать, что цикл диспетчеризации укладывается в заданный интервал тикера.
	DispatcherTickDuration *prometheus.HistogramVec

	// DispatcherTasksTotal — многомерный счетчик (Counter) отдельных задач, прошедших через диспетчер.
	// Позволяет отслеживать объем отправленных в пул задач (dispatched) и отброшенных
	// из-за переполнения очереди воркеров (dropped).
	DispatcherTasksTotal *prometheus.CounterVec

	// DispatcherBatchSize — многомерная гистограмма (Histogram) размера батча задач,
	// вычитанного диспетчером за один тик. Помогает тюнить лимит выборки (LIMIT) и частоту опроса.
	DispatcherBatchSize *prometheus.HistogramVec
)

// InitDispatcherMetrics выполняет потокобезопасную инициализацию и регистрацию метрик диспетчера (SchedulerDispatcher).
// Метод вызывается один раз на этапе старта приложения внутри инфраструктурного контейнера (InfraContainer).
func InitDispatcherMetrics() {
	// Бакеты для длительности одного тика диспетчера: от 1мс до 60с
	tickBuckets := []float64{0.001, 0.005, 0.01, 0.05, 0.1, 0.5, 1, 2.5, 5, 10, 30, 60}

	// Бакеты для размера батча за один проход: от 1 до 1000 задач
	batchBuckets := []float64{1, 5, 10, 25, 50, 100, 250, 500, 1000}

	// - dispatcher: логическое имя диспетчера (например, "outbox_dispatcher", "notification_dispatcher")
	// - status: результат итерации ("success", "empty", "error", "panicked")
	DispatcherTicksTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "dispatcher_ticks_total",
		Help: "Total number of dispatcher polling ticks broken down by dispatcher name and status.",
	}, []string{"dispatcher", "status"})

	DispatcherTickDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "dispatcher_tick_duration_seconds",
		Help:    "Duration of a single dispatcher tick cycle in seconds broken down by dispatcher name.",
		Buckets: tickBuckets,
	}, []string{"dispatcher"})

	// - dispatcher: логическое имя диспетчера
	// - status: судьба конкретной задачи ("dispatched", "dropped", "error")
	DispatcherTasksTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "dispatcher_tasks_total",
		Help: "Total number of tasks handled by dispatcher broken down by dispatcher name and status.",
	}, []string{"dispatcher", "status"})

	DispatcherBatchSize = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "dispatcher_batch_size",
		Help:    "Number of tasks fetched in a single dispatcher tick broken down by dispatcher name.",
		Buckets: batchBuckets,
	}, []string{"dispatcher"})
}
