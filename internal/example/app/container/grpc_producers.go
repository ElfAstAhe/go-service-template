package container

import (
	"fmt"

	"github.com/ElfAstAhe/go-service-template/internal/example/config"
	"github.com/ElfAstAhe/go-service-template/internal/example/facade"
	appgrpc "github.com/ElfAstAhe/go-service-template/internal/example/transport/grpc"
	pb "github.com/ElfAstAhe/go-service-template/pkg/api/grpc/example/v1/example-service/v1"
	"github.com/ElfAstAhe/go-service-template/pkg/container"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	pkggrpc "github.com/ElfAstAhe/go-service-template/pkg/transport/grpc"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
	"google.golang.org/grpc"
	"google.golang.org/grpc/keepalive"
)

func (gc *GRPCContainer) registerServices(server *grpc.Server) error {
	testSvcInst, err := container.GetInstance[*appgrpc.TestGRPCService](InstanceTestGRPCService)
	if err != nil {
		return errs.NewContainerError(gc.GetName(), fmt.Sprintf("register service: retrieve instance [%s] failed", InstanceApplicationReadyz), err)
	}
	test2SvcInst, err := container.GetInstance[*appgrpc.Test2GRPCService](InstanceTest2GRPCService)
	if err != nil {
		return errs.NewContainerError(gc.GetName(), fmt.Sprintf("register service: retrieve instance [%s] failed", InstanceApplicationReadyz), err)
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
func (gc *GRPCContainer) producerGRPCRunner() (any, error) {
	confInst, err := container.GetInstance[*config.Config](InstanceConfig)
	if err != nil {
		return nil, errs.NewContainerError(gc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceConfig), err)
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
			pkggrpc.WithServerMaxConcurrentStreams(uint32(confInst.GRPC.MaxConcurrentStreams)),
			pkggrpc.WithServerKeepaliveParams(keepAlive),
			pkggrpc.WithServerKeepaliveEnforcementPolicy(enforcementPolicy),
			pkggrpc.WithServerSecure(confInst.GRPC.Secure),
			pkggrpc.WithServerTLSCertificates(confInst.GRPC.CertificatePath, confInst.GRPC.PrivateKeyPath),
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
