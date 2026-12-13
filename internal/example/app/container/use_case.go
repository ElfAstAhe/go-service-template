package container

import (
	"context"
	"errors"

	"github.com/ElfAstAhe/go-service-template/pkg/container"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
)

const (
	InstanceUnitOfWork       string = "unit-of-work"
	InstanceTestGetUC        string = "TestGetUC"
	InstanceTestGetByCodeUC  string = "TestGetByCodeUC"
	InstanceTestListUC       string = "TestListUC"
	InstanceTestSaveUC       string = "TestSaveUC"
	InstanceTestDeleteUC     string = "TestDeleteUC"
	InstanceTest2GetUC       string = "test2-get-use-case-uc"
	InstanceTest2GetByCodeUC string = "test2-get-by-code-uc"
	InstanceTest2ListUC      string = "test2-list-uc"
	InstanceTest2SaveUC      string = "test2-save-uc"
	InstanceTest2DeleteUC    string = "test2-delete-uc"
)

type UseCaseContainer struct {
	*container.BaseLazyContainer
}

var _ container.Container = (*UseCaseContainer)(nil)
var _ container.LazyContainer = (*UseCaseContainer)(nil)

func NewUseCaseContainer(
	orchestrator container.Orchestrator,
) *UseCaseContainer {
	return &UseCaseContainer{
		BaseLazyContainer: container.NewBaseLazyContainer(
			container.WithLazyName(UseCaseContainerName),
			container.WithLazyOrchestrator(orchestrator),
		),
	}
}

func (ucc *UseCaseContainer) Init(ctx context.Context) error {
	err := errors.Join(
		ucc.RegisterProvider(InstanceUnitOfWork, ucc.producerUnitOfWork),
		ucc.RegisterProvider(InstanceTestGetUC, ucc.producerTestGetUC),
		ucc.RegisterProvider(InstanceTestGetByCodeUC, ucc.producerTestGetByCodeUC),
		ucc.RegisterProvider(InstanceTestListUC, ucc.producerTestListUC),
		ucc.RegisterProvider(InstanceTestSaveUC, ucc.producerTestSaveUC),
		ucc.RegisterProvider(InstanceTestDeleteUC, ucc.producerTestDeleteUC),
		ucc.RegisterProvider(InstanceTest2GetUC, ucc.producerTest2GetUC),
		ucc.RegisterProvider(InstanceTest2GetByCodeUC, ucc.producerTest2GetByCodeUC),
		ucc.RegisterProvider(InstanceTest2ListUC, ucc.producerTest2ListUC),
		ucc.RegisterProvider(InstanceTest2SaveUC, ucc.producerTest2SaveUC),
		ucc.RegisterProvider(InstanceTest2DeleteUC, ucc.producerTest2DeleteUC),
	)
	if err != nil {
		return errs.NewContainerError(ucc.GetName(), "container init: register providers failed", err)
	}

	return nil
}
