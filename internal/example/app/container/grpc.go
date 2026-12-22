package container

import (
	"context"
	"errors"

	"github.com/ElfAstAhe/go-service-template/pkg/container"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/infra/metrics"
)

const (
	InstanceTestGRPCService   string = "test-grpc-service"
	InstanceTest2GRPCService  string = "test2-grpc-service"
	InstanceGRPCAuthProviders string = "grpc-auth-providers"
	InstanceGRPCRunner        string = "grpcRunner"
)

type GRPCContainer struct {
	*container.BaseLazyContainer
}

var _ container.Container = (*GRPCContainer)(nil)
var _ container.LazyContainer = (*GRPCContainer)(nil)

func NewGRPCContainer(
	orchestrator container.Orchestrator,
) *GRPCContainer {
	return &GRPCContainer{
		BaseLazyContainer: container.NewBaseLazyContainer(
			container.WithLazyName(GRPCContainerName),
			container.WithLazyOrchestrator(orchestrator),
		),
	}
}

func (gc *GRPCContainer) Init(initCtx context.Context) error {
	err := errors.Join(
		gc.RegisterProvider(InstanceTestGRPCService, gc.producerTestGRPCService),
		gc.RegisterProvider(InstanceTest2GRPCService, gc.producerTest2GRPCService),
		gc.RegisterProvider(InstanceGRPCAuthProviders, gc.producerAuthProviders),
		gc.RegisterProvider(InstanceGRPCRunner, gc.producerGRPCRunner),
	)
	if err != nil {
		return errs.NewContainerError(gc.GetName(), "container init: register providers failed", err)
	}

	metrics.InitGRPCMetrics()

	return nil
}
