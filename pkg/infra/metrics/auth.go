package metrics

import (
	"sync"

	"github.com/prometheus/client_golang/prometheus"
)

// Константы исходов аутентификации для лейбла result.
const (
	AuthResultSuccess    = "success"
	AuthResultFailure    = "failure"
	AuthResultNilSubject = "nil_subject"
)

var (
	authMetricsOnce sync.Once

	// AuthAttemptsTotal — глобальный счётчик попыток аутентификации по провайдеру и результату.
	AuthAttemptsTotal *prometheus.CounterVec
	// AuthDurationSeconds — глобальная гистограмма длительности проверки аутентификации в секундах.
	AuthDurationSeconds *prometheus.HistogramVec
)

// InitAuthMetrics инициализирует и регистрирует стандартные Prometheus-метрики аутентификации
// в глобальном реестре по умолчанию. Повторные вызовы безопасны.
func InitAuthMetrics() {
	authMetricsOnce.Do(func() {
		attempts := prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "auth_attempts_total",
				Help: "Total number of authentication attempts partitioned by provider and result.",
			},
			[]string{"provider", "result"},
		)

		duration := prometheus.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "auth_duration_seconds",
				Help:    "Duration of authentication verification in seconds partitioned by provider and result.",
				Buckets: []float64{0.0005, 0.001, 0.0025, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1},
			},
			[]string{"provider", "result"},
		)

		prometheus.MustRegister(attempts, duration)

		AuthAttemptsTotal = attempts
		AuthDurationSeconds = duration
	})
}

// IncAuthAttempt увеличивает счётчик попыток аутентификации для указанного провайдера и исхода.
func IncAuthAttempt(provider, result string) {
	if AuthAttemptsTotal != nil {
		AuthAttemptsTotal.WithLabelValues(provider, result).Inc()
	}
}

// ObserveAuthDuration фиксирует длительность проверки аутентификации (в секундах) для указанного провайдера и исхода.
func ObserveAuthDuration(provider, result string, seconds float64) {
	if AuthDurationSeconds != nil {
		AuthDurationSeconds.WithLabelValues(provider, result).Observe(seconds)
	}
}
