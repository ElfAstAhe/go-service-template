package grpc

import (
	"context"
	"fmt"
	"net"
	"runtime/debug"
	"strings"
	"time"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/logger"
	"github.com/ElfAstAhe/go-service-template/pkg/transport"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
)

// ServerFactory собирает [grpc.Server] на основе [ServerOptions].
func ServerFactory(opts *ServerOptions) (*grpc.Server, error) {
	if err := opts.Validate(); err != nil {
		return nil, errs.NewInvalidArgumentErrorChain("opts", "validation failed", err)
	}

	serverOpts := make([]grpc.ServerOption, 0)
	if opts.ConnectionTimeout > 0 {
		serverOpts = append(serverOpts, grpc.ConnectionTimeout(opts.ConnectionTimeout))
	}
	if opts.MaxRecvMsgSize > 0 {
		serverOpts = append(serverOpts, grpc.MaxRecvMsgSize(opts.MaxRecvMsgSize))
	}
	if opts.MaxSendMsgSize > 0 {
		serverOpts = append(serverOpts, grpc.MaxSendMsgSize(opts.MaxSendMsgSize))
	}
	if opts.MaxConcurrentStreams > 0 {
		serverOpts = append(serverOpts, grpc.MaxConcurrentStreams(opts.MaxConcurrentStreams))
	}
	if !utils.IsNil(opts.KeepaliveParams) {
		serverOpts = append(serverOpts, grpc.KeepaliveParams(*opts.KeepaliveParams))
	}
	if !utils.IsNil(opts.KeepaliveEnforcementPolicy) {
		serverOpts = append(serverOpts, grpc.KeepaliveEnforcementPolicy(*opts.KeepaliveEnforcementPolicy))
	}
	if opts.Secure {
		creds := opts.Credentials
		if utils.IsNil(creds) {
			var err error
			creds, err = credentials.NewServerTLSFromFile(opts.CertificatePath, opts.PrivateKeyPath)
			if err != nil {
				return nil, errs.NewTlCommonError("ServerFactory", "load TLS credentials failed", err)
			}
		}
		serverOpts = append(serverOpts, grpc.Creds(creds))
	}
	for _, sh := range opts.StatsHandlers {
		serverOpts = append(serverOpts, grpc.StatsHandler(sh))
	}
	if len(opts.UnaryInterceptors) > 0 {
		serverOpts = append(serverOpts, grpc.ChainUnaryInterceptor(opts.UnaryInterceptors...))
	}
	if len(opts.StreamInterceptors) > 0 {
		serverOpts = append(serverOpts, grpc.ChainStreamInterceptor(opts.StreamInterceptors...))
	}
	serverOpts = append(serverOpts, opts.NativeOptions...)

	srv := grpc.NewServer(serverOpts...)
	if opts.EnableReflection {
		reflection.Register(srv)
	}
	if opts.EnableHealthCheck {
		healthSrv := health.NewServer()
		healthSrv.SetServingStatus("", grpc_health_v1.HealthCheckResponse_SERVING)
		grpc_health_v1.RegisterHealthServer(srv, healthSrv)
	}

	return srv, nil
}

// LaunchServer открывает сетевой слушатель (или использует переданный) и запускает [grpc.Server].
func LaunchServer(server *grpc.Server, opts *ServerLaunchOptions) error {
	log := logger.GetLogger("gRPC launcher")
	log.Debug("LaunchServer start")
	defer log.Debug("LaunchServer finish")

	if utils.IsNil(server) {
		return errs.NewInvalidArgumentError("server", "is required")
	}
	if err := opts.Validate(); err != nil {
		return errs.NewInvalidArgumentErrorChain("opts", "validation failed", err)
	}

	lis := opts.Listener
	if utils.IsNil(lis) {
		var err error
		lis, err = net.Listen(opts.Network, opts.Address)
		if err != nil {
			return errs.NewTlCommonError("LaunchServer", fmt.Sprintf("failed to create network listener at %s://%s", opts.Network, opts.Address), err)
		}
	}

	log.Infof("%s gRPC listen at %s", opts.RunnerInfo, lis.Addr().String())

	return server.Serve(lis)
}

// DefaultServerKeepaliveParams возвращает рекомендуемые параметры KeepAlive для gRPC-сервера в кластерной среде.
func DefaultServerKeepaliveParams() *keepalive.ServerParameters {
	return &keepalive.ServerParameters{
		MaxConnectionIdle:     5 * time.Minute,
		MaxConnectionAge:      30 * time.Minute,
		MaxConnectionAgeGrace: 10 * time.Second,
		Time:                  2 * time.Minute,
		Timeout:               20 * time.Second,
	}
}

// DefaultServerKeepaliveEnforcementPolicy возвращает рекомендуемую политику контроля клиентских пингов.
func DefaultServerKeepaliveEnforcementPolicy() *keepalive.EnforcementPolicy {
	return &keepalive.EnforcementPolicy{
		MinTime:             30 * time.Second,
		PermitWithoutStream: true,
	}
}

// PanicRecoveryHandlerContext перехватывает панику в gRPC-обработчиках,
// логирует ошибку со стектрейсом и идентификаторами трассировки из контекста
// и возвращает клиенту безопасную gRPC-ошибку со статусом [codes.Internal].
func PanicRecoveryHandlerContext(ctx context.Context, p any) error {
	log := logger.GetLogger("gRPC panic recovery")

	reqID := transport.RequestID(ctx)
	traceID := transport.TraceID(ctx)

	log.Errorf("request ID %s, trace ID %s, panic recovery : %v\n%s", reqID, traceID, p, debug.Stack())

	return status.Errorf(codes.Internal, "panic recovery: %v", p)
}

// BuildGRPCAuthSkipFunc формирует функцию-предикат пропуска аутентификации
// на основе списков публичных (nonSecure) и защищённых (secure) gRPC-методов.
//
// Каждый элемент списков может быть как полным именем метода ("/package.Service/Method"),
// так и префиксом сервиса ("/package.Service/").
//
// Логика принятия решения (возвращает true, если аутентификацию для RPC-вызова нужно пропустить):
//  1. Если метод совпал с nonSecure — возвращает true (явное исключение из проверки).
//  2. Если задан secure (режим whitelist защищённых методов) — возвращает true для всех методов вне secure.
//  3. Если оба списка пусты или nil — возвращает nil.
func BuildGRPCAuthSkipFunc(nonSecure, secure []string) func(context.Context, string) bool {
	nonSecureSet, nonSecurePrefixes := compileGRPCMethodRules(nonSecure)
	secureSet, securePrefixes := compileGRPCMethodRules(secure)

	hasNonSecure := len(nonSecureSet) > 0 || len(nonSecurePrefixes) > 0
	hasSecure := len(secureSet) > 0 || len(securePrefixes) > 0

	if !hasNonSecure && !hasSecure {
		return nil
	}

	return func(_ context.Context, fullMethod string) bool {
		if fullMethod == "" {
			return false
		}

		if hasNonSecure && matchGRPCMethodRule(fullMethod, nonSecureSet, nonSecurePrefixes) {
			return true
		}

		if hasSecure {
			return !matchGRPCMethodRule(fullMethod, secureSet, securePrefixes)
		}

		return false
	}
}

func compileGRPCMethodRules(items []string) (map[string]struct{}, []string) {
	if len(items) == 0 {
		return nil, nil
	}

	exact := make(map[string]struct{}, len(items))
	var prefixes []string

	for _, item := range items {
		p := strings.TrimSpace(item)
		if p == "" {
			continue
		}
		if !strings.HasPrefix(p, "/") {
			p = "/" + p
		}

		if strings.HasSuffix(p, "/") {
			prefixes = append(prefixes, p)
			continue
		}

		exact[p] = struct{}{}
	}

	return exact, prefixes
}

func matchGRPCMethodRule(fullMethod string, exact map[string]struct{}, prefixes []string) bool {
	if _, ok := exact[fullMethod]; ok {
		return true
	}

	for _, prefix := range prefixes {
		if strings.HasPrefix(fullMethod, prefix) {
			return true
		}
	}

	return false
}
