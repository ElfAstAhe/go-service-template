package container

import (
	"fmt"
	"math"

	"github.com/ElfAstAhe/go-service-template/internal/example/config"
	"github.com/ElfAstAhe/go-service-template/internal/example/facade"
	appgrpc "github.com/ElfAstAhe/go-service-template/internal/example/transport/grpc"
	pb "github.com/ElfAstAhe/go-service-template/pkg/api/grpc/example/v1/example-service/v1"
	"github.com/ElfAstAhe/go-service-template/pkg/container"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	pkggrpc "github.com/ElfAstAhe/go-service-template/pkg/transport/grpc"
	"github.com/ElfAstAhe/go-service-template/pkg/transport/grpc/auth"
	"github.com/ElfAstAhe/go-service-template/pkg/transport/grpc/interceptors"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/recovery"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/reflection/grpc_reflection_v1"
	"google.golang.org/grpc/reflection/grpc_reflection_v1alpha"
)

func (gc *GRPCContainer) registerServices(server *grpc.Server) error {
	testSvcInst, err := container.GetInstance[*appgrpc.TestGRPCService](InstanceTestGRPCService)
	if err != nil {
		return errs.NewContainerError(gc.GetName(), fmt.Sprintf("register service: retrieve instance [%s] failed", InstanceTestGRPCService), err)
	}
	test2SvcInst, err := container.GetInstance[*appgrpc.Test2GRPCService](InstanceTest2GRPCService)
	if err != nil {
		return errs.NewContainerError(gc.GetName(), fmt.Sprintf("register service: retrieve instance [%s] failed", InstanceTest2GRPCService), err)
	}

	pb.RegisterTestServiceServer(server, testSvcInst)
	pb.RegisterTest2ServiceServer(server, test2SvcInst)

	return nil
}

//goland:noinspection DuplicatedCode
func (gc *GRPCContainer) producerTestGRPCService() (any, error) {
	testFacadeInst, err := container.GetInstance[facade.Test](InstanceTestFacade)
	if err != nil {
		return nil, errs.NewContainerError(gc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceTestFacade), err)
	}

	return appgrpc.NewTestGRPCService(testFacadeInst), nil
}

//goland:noinspection DuplicatedCode
func (gc *GRPCContainer) producerTest2GRPCService() (any, error) {
	testFacadeInst, err := container.GetInstance[facade.Test2Facade](InstanceTest2Facade)
	if err != nil {
		return nil, errs.NewContainerError(gc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceTest2Facade), err)
	}

	return appgrpc.NewTest2GRPCService(testFacadeInst), nil
}

//goland:noinspection DuplicatedCode
func (gc *GRPCContainer) producerAuthProviders() (any, error) {
	confInst, err := container.GetInstance[*config.Config](InstanceConfig)
	if err != nil {
		return nil, errs.NewContainerError(gc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceConfig), err)
	}
	if utils.IsNil(confInst) || utils.IsNil(confInst.Auth) {
		return nil, errs.NewContainerError(gc.GetName(), "producer: auth configs is required", nil)
	}
	var providers = make([]*auth.GRPCAuthProvider, 0)
	// JWT
	if !utils.IsNil(confInst.Auth.JWT) && confInst.Auth.JWT.Enabled {
		jwtAuthProviderInst, err := container.GetInstance[*auth.GRPCAuthProvider](InstanceGRPCJWTAuthProvider)
		if err != nil {
			return nil, errs.NewContainerError(gc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceGRPCJWTAuthProvider), err)
		}
		providers = append(providers, jwtAuthProviderInst)
	}

	return providers, nil
}

//goland:noinspection DuplicatedCode
func (gc *GRPCContainer) producerGRPCRunner() (any, error) {
	confInst, err := container.GetInstance[*config.Config](InstanceConfig)
	if err != nil {
		return nil, errs.NewContainerError(gc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceConfig), err)
	}
	authProvidersInst, err := container.GetInstance[[]*auth.GRPCAuthProvider](InstanceGRPCAuthProviders)
	if err != nil {
		return nil, errs.NewContainerError(gc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceGRPCAuthProviders), err)
	}
	var keepAlive *keepalive.ServerParameters
	if !utils.IsNil(confInst.GRPC.KeepAlive) {
		keepAlive = &keepalive.ServerParameters{
			MaxConnectionIdle:     confInst.GRPC.KeepAlive.MaxConnIdle,
			MaxConnectionAge:      confInst.GRPC.KeepAlive.MaxConnAge,
			MaxConnectionAgeGrace: confInst.GRPC.KeepAlive.MaxConnAgeGrace,
			Time:                  confInst.GRPC.KeepAlive.Time,
			Timeout:               confInst.GRPC.KeepAlive.Timeout,
		}
	}
	var enforcementPolicy *keepalive.EnforcementPolicy
	if !utils.IsNil(confInst.GRPC.EnforcementPolicy) {
		enforcementPolicy = &keepalive.EnforcementPolicy{
			MinTime:             confInst.GRPC.EnforcementPolicy.MinTime,
			PermitWithoutStream: confInst.GRPC.EnforcementPolicy.PermitWithoutStream,
		}
	}

	res, err := pkggrpc.NewRunner(
		pkggrpc.WithRunnerName("grpc-runner"),
		pkggrpc.WithRunnerShutdownTimeout(confInst.GRPC.ShutdownTimeout),
		pkggrpc.WithRunnerServerOptions(
			pkggrpc.WithServerConnectionTimeout(confInst.GRPC.Timeout),
			pkggrpc.WithServerMaxRecvMsgSize(confInst.GRPC.MaxRecvMsgSize),
			pkggrpc.WithServerMaxSendMsgSize(confInst.GRPC.MaxSendMsgSize),
			pkggrpc.WithServerMaxConcurrentStreams(uint32(min(max(0, confInst.GRPC.MaxConcurrentStreams), math.MaxUint32))),
			pkggrpc.WithServerKeepaliveParams(keepAlive),
			pkggrpc.WithServerKeepaliveEnforcementPolicy(enforcementPolicy),
			pkggrpc.WithServerSecure(confInst.GRPC.Secure),
			pkggrpc.WithServerTLSCertificates(confInst.GRPC.CertificatePath, confInst.GRPC.PrivateKeyPath),
			pkggrpc.WithServerStatsHandler(otelgrpc.NewServerHandler()),
			// unary
			pkggrpc.WithServerUnaryInterceptor(interceptors.RequestIDExtractorUSInterceptor(
				interceptors.MDXRequestID,
				interceptors.MDXCorrelationID,
				interceptors.MDRequestID,
			)),
			pkggrpc.WithServerUnaryInterceptor(interceptors.TraceIDExtractorUSInterceptor(
				interceptors.MDXCloudTraceContext,
				interceptors.MDTraceParent,
				interceptors.MDXTraceID,
				interceptors.MDTraceID,
			)),
			pkggrpc.WithServerUnaryInterceptor(interceptors.NewDefaultRealIPExtractorUSInterceptor().UnaryServerInterceptor()),
			pkggrpc.WithServerUnaryInterceptor(interceptors.UnaryAuthInterceptor(
				authProvidersInst,
				confInst.GRPC.Strict,
				pkggrpc.BuildGRPCAuthSkipFunc(
					[]string{
						grpc_reflection_v1.ServerReflection_ServerReflectionInfo_FullMethodName,
						grpc_reflection_v1alpha.ServerReflection_ServerReflectionInfo_FullMethodName,
						grpc_health_v1.Health_Check_FullMethodName,
						grpc_health_v1.Health_List_FullMethodName,
						grpc_health_v1.Health_Watch_FullMethodName,
						pb.TestService_Find_FullMethodName,
						pb.TestService_FindByCode_FullMethodName,
						pb.TestService_List_FullMethodName,
						pb.TestService_Save_FullMethodName,
						pb.TestService_Delete_FullMethodName,
						pb.Test2Service_Find_FullMethodName,
						pb.Test2Service_FindByCode_FullMethodName,
						pb.Test2Service_List_FullMethodName,
						pb.Test2Service_Save_FullMethodName,
						pb.Test2Service_Delete_FullMethodName,
					},
					[]string{},
				),
				nil,
			)),
			pkggrpc.WithServerUnaryInterceptor(recovery.UnaryServerInterceptor(recovery.WithRecoveryHandlerContext(pkggrpc.PanicRecoveryHandlerContext))),
			// stream
			pkggrpc.WithServerStreamInterceptor(interceptors.RequestIDExtractorSSInterceptor(
				interceptors.MDXRequestID,
				interceptors.MDXCorrelationID,
				interceptors.MDRequestID,
			)),
			pkggrpc.WithServerStreamInterceptor(interceptors.TraceIDExtractorSSInterceptor(
				interceptors.MDXCloudTraceContext,
				interceptors.MDTraceParent,
				interceptors.MDXTraceID,
				interceptors.MDTraceID,
			)),
			pkggrpc.WithServerStreamInterceptor(interceptors.StreamAuthInterceptor(
				authProvidersInst,
				confInst.GRPC.Strict,
				pkggrpc.BuildGRPCAuthSkipFunc(
					[]string{
						grpc_reflection_v1.ServerReflection_ServerReflectionInfo_FullMethodName,
						grpc_reflection_v1alpha.ServerReflection_ServerReflectionInfo_FullMethodName,
						grpc_health_v1.Health_Check_FullMethodName,
						grpc_health_v1.Health_List_FullMethodName,
						grpc_health_v1.Health_Watch_FullMethodName,
						pb.TestService_Find_FullMethodName,
						pb.TestService_FindByCode_FullMethodName,
						pb.TestService_List_FullMethodName,
						pb.TestService_Save_FullMethodName,
						pb.TestService_Delete_FullMethodName,
						pb.Test2Service_Find_FullMethodName,
						pb.Test2Service_FindByCode_FullMethodName,
						pb.Test2Service_List_FullMethodName,
						pb.Test2Service_Save_FullMethodName,
						pb.Test2Service_Delete_FullMethodName,
					},
					[]string{},
				),
				nil,
			)),
			pkggrpc.WithServerStreamInterceptor(recovery.StreamServerInterceptor(recovery.WithRecoveryHandlerContext(pkggrpc.PanicRecoveryHandlerContext))),
			// reflection
			pkggrpc.WithServerReflection(confInst.GRPC.EnableReflection),
			// health check
			pkggrpc.WithServerHealthCheck(confInst.GRPC.EnableHealthCheck),
		),
		pkggrpc.WithRunnerLaunchOptions(
			pkggrpc.WithLaunchNetwork(confInst.GRPC.Network),
			pkggrpc.WithLaunchAddress(confInst.GRPC.Address),
			pkggrpc.WithLaunchRunnerInfo("grpc-runner"),
		),
		pkggrpc.WithRunnerServerProducer(pkggrpc.ServerFactory),
		pkggrpc.WithRunnerServiceRegistrar(gc.registerServices),
		pkggrpc.WithRunnerServerLauncher(pkggrpc.LaunchServer),
	)
	if err != nil {
		return nil, errs.NewContainerError(gc.GetName(), fmt.Sprintf("producer: create %s failed", InstanceGRPCRunner), err)
	}

	return res, nil
}
