package grpc

import (
	"math"
	"strings"
	"time"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/stats"
)

// Значения параметров gRPC-сервера по умолчанию.
const (
	// DefaultConnectionTimeout определяет таймаут установки HTTP/2-соединения по умолчанию.
	DefaultConnectionTimeout time.Duration = 120 * time.Second

	// DefaultMaxRecvMsgSize определяет максимальный размер принимаемого gRPC-сообщения по умолчанию (4 МБ).
	DefaultMaxRecvMsgSize int = 4 << 20

	// DefaultMaxSendMsgSize определяет максимальный размер отправляемого gRPC-сообщения по умолчанию.
	DefaultMaxSendMsgSize int = math.MaxInt32
)

// ServerOption определяет функциональную опцию настройки [ServerOptions].
type ServerOption func(*ServerOptions)

// ServerOptions инкапсулирует конфигурацию экземпляра [grpc.Server]:
// таймауты, лимиты сообщений, политики KeepAlive, TLS-учётные данные,
// обработчики статистики, цепочки интерцепторов и сервисные расширения.
type ServerOptions struct {
	ConnectionTimeout          time.Duration
	MaxRecvMsgSize             int
	MaxSendMsgSize             int
	MaxConcurrentStreams       uint32
	KeepaliveParams            *keepalive.ServerParameters
	KeepaliveEnforcementPolicy *keepalive.EnforcementPolicy

	Secure          bool
	CertificatePath string
	PrivateKeyPath  string
	Credentials     credentials.TransportCredentials

	StatsHandlers      []stats.Handler
	UnaryInterceptors  []grpc.UnaryServerInterceptor
	StreamInterceptors []grpc.StreamServerInterceptor
	NativeOptions      []grpc.ServerOption // пойдут в самом конце ServerFactory

	EnableReflection  bool
	EnableHealthCheck bool
}

// NewServerOptions возвращает экземпляр [ServerOptions] со значениями по умолчанию.
func NewServerOptions() *ServerOptions {
	return &ServerOptions{
		ConnectionTimeout:          DefaultConnectionTimeout,
		MaxRecvMsgSize:             DefaultMaxRecvMsgSize,
		MaxSendMsgSize:             DefaultMaxSendMsgSize,
		KeepaliveParams:            DefaultServerKeepaliveParams(),
		KeepaliveEnforcementPolicy: DefaultServerKeepaliveEnforcementPolicy(),
		StatsHandlers:              make([]stats.Handler, 0),
		UnaryInterceptors:          make([]grpc.UnaryServerInterceptor, 0),
		StreamInterceptors:         make([]grpc.StreamServerInterceptor, 0),
		NativeOptions:              make([]grpc.ServerOption, 0),
	}
}

// Validate проверяет согласованность и допустимость параметров gRPC-сервера.
//
// Возвращает ошибку, если структура равна nil, указаны отрицательные лимиты/таймауты
// либо при включённом режиме Secure не заданы ни [credentials.TransportCredentials],
// ни оба пути к файлам TLS-сертификата и приватного ключа.
func (so *ServerOptions) Validate() error {
	if utils.IsNil(so) {
		return errs.NewTlCommonError("ServerOptions.Validate", "server options is nil", nil)
	}
	if so.ConnectionTimeout < 0 {
		return errs.NewTlCommonError("ServerOptions.Validate", "connection timeout must be greater than or equal to zero", nil)
	}
	if so.MaxRecvMsgSize < 0 {
		return errs.NewTlCommonError("ServerOptions.Validate", "max recv msg size must be greater than or equal to zero", nil)
	}
	if so.MaxSendMsgSize < 0 {
		return errs.NewTlCommonError("ServerOptions.Validate", "max send msg size must be greater than or equal to zero", nil)
	}
	if so.Secure && utils.IsNil(so.Credentials) {
		if strings.TrimSpace(so.CertificatePath) == "" {
			return errs.NewTlCommonError("ServerOptions.Validate", "certificate path is required when secure mode is enabled", nil)
		}
		if strings.TrimSpace(so.PrivateKeyPath) == "" {
			return errs.NewTlCommonError("ServerOptions.Validate", "private key path is required when secure mode is enabled", nil)
		}
	}

	return nil
}

// WithServerConnectionTimeout задаёт таймаут установки соединения (включая HTTP/2 handshake).
func WithServerConnectionTimeout(timeout time.Duration) ServerOption {
	return func(so *ServerOptions) {
		so.ConnectionTimeout = timeout
	}
}

// WithServerMaxRecvMsgSize задаёт максимальный размер принимаемого сообщения в байтах.
func WithServerMaxRecvMsgSize(size int) ServerOption {
	return func(so *ServerOptions) {
		so.MaxRecvMsgSize = size
	}
}

// WithServerMaxSendMsgSize задаёт максимальный размер отправляемого сообщения в байтах.
func WithServerMaxSendMsgSize(size int) ServerOption {
	return func(so *ServerOptions) {
		so.MaxSendMsgSize = size
	}
}

// WithServerMaxConcurrentStreams задаёт лимит одновременных HTTP/2-потоков на одно соединение.
func WithServerMaxConcurrentStreams(limit uint32) ServerOption {
	return func(so *ServerOptions) {
		so.MaxConcurrentStreams = limit
	}
}

// WithServerKeepaliveParams задаёт параметры поддержания активности соединений [keepalive.ServerParameters].
func WithServerKeepaliveParams(params *keepalive.ServerParameters) ServerOption {
	return func(so *ServerOptions) {
		so.KeepaliveParams = params
	}
}

// WithServerKeepaliveEnforcementPolicy задаёт политику контроля клиентских ping-запросов.
func WithServerKeepaliveEnforcementPolicy(policy *keepalive.EnforcementPolicy) ServerOption {
	return func(so *ServerOptions) {
		so.KeepaliveEnforcementPolicy = policy
	}
}

// WithServerSecure включает или отключает режим защищённого TLS-соединения.
func WithServerSecure(secure bool) ServerOption {
	return func(so *ServerOptions) {
		so.Secure = secure
	}
}

// WithServerTLSCertificates задаёт пути к файлам TLS-сертификата и приватного ключа сервера.
func WithServerTLSCertificates(certPath, keyPath string) ServerOption {
	return func(so *ServerOptions) {
		so.CertificatePath = certPath
		so.PrivateKeyPath = keyPath
	}
}

// WithServerCredentials инжектирует готовые транспортные учётные данные [credentials.TransportCredentials]
// (например, для mTLS или кастомного провайдера сертификатов).
func WithServerCredentials(creds credentials.TransportCredentials) ServerOption {
	return func(so *ServerOptions) {
		so.Credentials = creds
	}
}

// WithServerStatsHandler добавляет обработчик статистики/трассировки [stats.Handler] (например, otelgrpc.NewServerHandler()).
func WithServerStatsHandler(handler stats.Handler) ServerOption {
	return func(so *ServerOptions) {
		if !utils.IsNil(handler) {
			so.StatsHandlers = append(so.StatsHandlers, handler)
		}
	}
}

// WithServerUnaryInterceptor добавляет унарный серверный интерцептор в цепочку обработки.
func WithServerUnaryInterceptor(interceptor grpc.UnaryServerInterceptor) ServerOption {
	return func(so *ServerOptions) {
		if !utils.IsNil(interceptor) {
			so.UnaryInterceptors = append(so.UnaryInterceptors, interceptor)
		}
	}
}

// WithServerStreamInterceptor добавляет потоковый серверный интерцептор в цепочку обработки.
func WithServerStreamInterceptor(interceptor grpc.StreamServerInterceptor) ServerOption {
	return func(so *ServerOptions) {
		if !utils.IsNil(interceptor) {
			so.StreamInterceptors = append(so.StreamInterceptors, interceptor)
		}
	}
}

// WithServerNativeOption добавляет нативную опцию [grpc.ServerOption] напрямую в конструктор [grpc.NewServer].
func WithServerNativeOption(opt grpc.ServerOption) ServerOption {
	return func(so *ServerOptions) {
		if !utils.IsNil(opt) {
			so.NativeOptions = append(so.NativeOptions, opt)
		}
	}
}

// WithServerReflection включает или отключает регистрацию службы gRPC Server Reflection.
func WithServerReflection(enabled bool) ServerOption {
	return func(so *ServerOptions) {
		so.EnableReflection = enabled
	}
}

// WithServerHealthCheck включает или отключает регистрацию стандартной службы проверки состояния grpc_health_v1.
func WithServerHealthCheck(enabled bool) ServerOption {
	return func(so *ServerOptions) {
		so.EnableHealthCheck = enabled
	}
}
