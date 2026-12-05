package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// GRPCServerRequestsTotal — многомерный счетчик (Counter) входящих gRPC-вызовов.
	// Позволяет отслеживать RPS и распределение статусов завершения (OK, InvalidArgument, Internal и др.)
	// по каждому сервису и методу RPC.
	GRPCServerRequestsTotal *prometheus.CounterVec

	// GRPCServerRequestDuration — многомерная гистограмма (Histogram) длительности обработки входящих gRPC-вызовов.
	// Используется для расчета перцентилей задержки (p95, p99) на стороне сервера.
	GRPCServerRequestDuration *prometheus.HistogramVec

	// GRPCServerInFlight — датчик (Gauge) текущего количества активных (выполняемых прямо сейчас)
	// входящих gRPC-запросов. Помогает выявлять зависшие хендлеры и перегрузку воркеров.
	GRPCServerInFlight *prometheus.GaugeVec

	// GRPCClientRequestsTotal — многомерный счетчик (Counter) исходящих gRPC-вызовов к внешним сервисам.
	// Позволяет отслеживать частоту обращений и долю ошибок (Error Rate) при межсервисном взаимодействии.
	GRPCClientRequestsTotal *prometheus.CounterVec

	// GRPCClientRequestDuration — многомерная гистограмма (Histogram) длительности исходящих gRPC-вызовов.
	// Позволяет изолировать деградацию downstream-сервисов и сетевые задержки.
	GRPCClientRequestDuration *prometheus.HistogramVec
)

// InitGRPCMetrics выполняет потокобезопасную инициализацию и регистрацию системных метрик gRPC-слоя
// (для сервера и клиента).
// Метод вызывается один раз на этапе старта приложения внутри инфраструктурного контейнера (InfraContainer).
func InitGRPCMetrics() {
	// Стандартные бакеты для синхронного RPC-взаимодействия (от 5мс до 5с)
	rpcBuckets := []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5}

	// --- Метрики gRPC-сервера ---

	// - service: полное имя protobuf-сервиса (например, "user.v1.UserService")
	// - method: имя RPC-метода (например, "GetUser")
	// - type: тип RPC ("unary", "client_stream", "server_stream", "bidi_stream")
	// - code: строковый gRPC статус-код (status.Code(err).String(), например "OK", "NotFound", "Internal")
	GRPCServerRequestsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "grpc_server_requests_total",
		Help: "Total number of incoming gRPC requests broken down by service, method, rpc type and status code.",
	}, []string{"service", "method", "type", "code"})

	GRPCServerRequestDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "grpc_server_request_duration_seconds",
		Help:    "Duration of incoming gRPC requests in seconds broken down by service, method and rpc type.",
		Buckets: rpcBuckets,
	}, []string{"service", "method", "type"})

	GRPCServerInFlight = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "grpc_server_requests_in_flight",
		Help: "Current number of active incoming gRPC requests being processed.",
	}, []string{"service", "method", "type"})

	// --- Метрики gRPC-клиента ---

	GRPCClientRequestsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "grpc_client_requests_total",
		Help: "Total number of outgoing gRPC requests broken down by service, method, rpc type and status code.",
	}, []string{"service", "method", "type", "code"})

	GRPCClientRequestDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "grpc_client_request_duration_seconds",
		Help:    "Duration of outgoing gRPC requests in seconds broken down by service, method and rpc type.",
		Buckets: rpcBuckets,
	}, []string{"service", "method", "type"})
}
