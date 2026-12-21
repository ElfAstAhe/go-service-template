package container

import (
	"context"
	"errors"

	"github.com/ElfAstAhe/go-service-template/pkg/container"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
)

const (
	InstanceTestFacade      string = "TestFacade"
	InstanceTest2Facade     string = "test2-facade"
	InstanceTest2FacadeRBAC string = "test2-facade-rbac"
)

type FacadeContainer struct {
	*container.BaseLazyContainer
}

var _ container.Container = (*FacadeContainer)(nil)
var _ container.LazyContainer = (*FacadeContainer)(nil)

func NewFacadeContainer(
	orchestrator container.Orchestrator,
) *FacadeContainer {
	return &FacadeContainer{
		BaseLazyContainer: container.NewBaseLazyContainer(
			container.WithLazyName(FacadeContainerName),
			container.WithLazyOrchestrator(orchestrator),
		),
	}
}

func (fc *FacadeContainer) Init(ctx context.Context) error {
	err := errors.Join(
		fc.RegisterProvider(InstanceTestFacade, fc.producerTestFacade),
		fc.RegisterProvider(InstanceTest2Facade, fc.producerTest2Facade),
		fc.RegisterProvider(InstanceTest2FacadeRBAC, fc.producerTest2FacadeRBAC),
	)
	if err != nil {
		return errs.NewContainerError(fc.GetName(), "container init: register providers failed", err)
	}

	return nil
}
