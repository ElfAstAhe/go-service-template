package middleware

import (
	"net/http"
	"strconv"
	"time"

	"github.com/ElfAstAhe/go-service-template/pkg/infra/metrics"
	"github.com/prometheus/client_golang/prometheus"
	"go.opentelemetry.io/otel/trace"
)

// RoutePatternExtractor определяет функцию извлечения шаблона маршрута (например, "/api/v1/users/{id}")
// из входящего HTTP-запроса для предотвращения High Cardinality в метриках.
type RoutePatternExtractor func(r *http.Request) string

// MetricsMiddleware возвращает унифицированный HTTP middleware для сбора Prometheus-метрик
// количества запросов и гистограмм задержек (Latency) с поддержкой OpenMetrics Exemplars.
//
// Параметр patternExtractor позволяет подключить любой роутер (chi, gorilla/mux, std ServeMux)
// без привязки middleware к конкретной реализации маршрутизатора.
func MetricsMiddleware(patternExtractor RoutePatternExtractor) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ww := newMetricsResponseWriter(w)
			start := time.Now()

			defer func() {
				var path string
				if patternExtractor != nil {
					path = patternExtractor(r)
				}
				if path == "" {
					path = "unknown"
				}

				duration := time.Since(start).Seconds()
				status := strconv.Itoa(ww.statusCode)

				var exemplar prometheus.Labels
				if span := trace.SpanContextFromContext(r.Context()); span.IsSampled() {
					exemplar = prometheus.Labels{"traceID": span.TraceID().String()}
				}

				metrics.HTTPRequestsTotal.WithLabelValues(r.Method, path, status).Inc()

				observer := metrics.HTTPRequestDuration.WithLabelValues(r.Method, path)
				if exemplar != nil {
					if ex, ok := observer.(prometheus.ExemplarObserver); ok {
						ex.ObserveWithExemplar(duration, exemplar)
					} else {
						observer.Observe(duration)
					}
				} else {
					observer.Observe(duration)
				}
			}()

			next.ServeHTTP(ww, r)
		})
	}
}

// metricsResponseWriter — обертка над [http.ResponseWriter], перехватывающая HTTP-статус ответа
// для последующей записи в метрики.
// Гарантирует однократную фиксацию кода статуса при множественных вызовах [metricsResponseWriter.WriteHeader].
type metricsResponseWriter struct {
	http.ResponseWriter
	statusCode  int
	wroteHeader bool
}

// newMetricsResponseWriter создает экземпляр [metricsResponseWriter] со статусом по умолчанию [http.StatusOK].
func newMetricsResponseWriter(w http.ResponseWriter) *metricsResponseWriter {
	return &metricsResponseWriter{
		ResponseWriter: w,
		statusCode:     http.StatusOK,
	}
}

// WriteHeader фиксирует HTTP-статус ответа при первом вызове и делегирует запись нижележащему [http.ResponseWriter].
// Повторные вызовы игнорируются во избежание перезаписи исходного статуса и предупреждений стандартной библиотеки.
func (w *metricsResponseWriter) WriteHeader(code int) {
	if !w.wroteHeader {
		w.statusCode = code
		w.wroteHeader = true
		w.ResponseWriter.WriteHeader(code)
	}
}

// Write записывает тело HTTP-ответа, предварительно фиксируя статус [http.StatusOK],
// если [metricsResponseWriter.WriteHeader] еще не был вызван явно.
func (w *metricsResponseWriter) Write(b []byte) (int, error) {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(b)
}

// Unwrap возвращает исходный [http.ResponseWriter] для совместимости с [http.ResponseController].
func (w *metricsResponseWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}
