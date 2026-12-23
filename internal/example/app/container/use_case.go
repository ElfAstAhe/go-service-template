package container

import (
	"context"
	"errors"

	"github.com/ElfAstAhe/go-service-template/pkg/container"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
)

const (
	InstanceUnitOfWork string = "unit-of-work"

	InstanceTestGetUC      string = "test-get-uc"
	InstanceTestGetRawUC   string = "test-get-raw-uc"
	InstanceTestGetTraceUC string = "test-get-trace-uc"

	InstanceTestGetByCodeUC      string = "test-get-by-code-uc"
	InstanceTestGetByCodeRawUC   string = "test-get-by-code-raw-uc"
	InstanceTestGetByCodeTraceUC string = "test-get-by-code-trace-uc"

	InstanceTestListUC      string = "test-list-uc"
	InstanceTestListRawUC   string = "test-list-raw-uc"
	InstanceTestListTraceUC string = "test-list-trace-uc"

	InstanceTestSaveUC      string = "test-save-uc"
	InstanceTestSaveRawUC   string = "test-save-raw-uc"
	InstanceTestSaveTraceUC string = "test-save-trace-uc"

	InstanceTestDeleteUC      string = "test-delete-uc"
	InstanceTestDeleteRawUC   string = "test-delete-raw-uc"
	InstanceTestDeleteTraceUC string = "test-delete-trace-uc"

	InstanceTest2GetUC      string = "test2-get-uc"
	InstanceTest2GetRawUC   string = "test2-get-raw-uc"
	InstanceTest2GetTraceUC string = "test2-get-trace-uc"

	InstanceTest2GetByCodeUC      string = "test2-get-by-code-uc"
	InstanceTest2GetByCodeRawUC   string = "test2-get-by-code-raw-uc"
	InstanceTest2GetByCodeTraceUC string = "test2-get-by-code-trace-uc"

	InstanceTest2ListUC      string = "test2-list-uc"
	InstanceTest2ListRawUC   string = "test2-list-raw-uc"
	InstanceTest2ListTraceUC string = "test2-list-trace-uc"

	InstanceTest2SaveUC      string = "test2-save-uc"
	InstanceTest2SaveRawUC   string = "test2-save-raw-uc"
	InstanceTest2SaveTraceUC string = "test2-save-trace-uc"

	InstanceTest2DeleteUC      string = "test2-delete-uc"
	InstanceTest2DeleteRawUC   string = "test2-delete-raw-uc"
	InstanceTest2DeleteTraceUC string = "test2-delete-trace-uc"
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

		ucc.RegisterProvider(InstanceTestGetRawUC, ucc.producerTestGetRawUC),
		ucc.RegisterProvider(InstanceTestGetTraceUC, ucc.producerTestGetTraceUC),
		ucc.RegisterProvider(InstanceTestGetUC, ucc.producerTestGetUC),

		ucc.RegisterProvider(InstanceTestGetByCodeRawUC, ucc.producerTestGetByCodeRawUC),
		ucc.RegisterProvider(InstanceTestGetByCodeTraceUC, ucc.producerTestGetByCodeTraceUC),
		ucc.RegisterProvider(InstanceTestGetByCodeUC, ucc.producerTestGetByCodeUC),

		ucc.RegisterProvider(InstanceTestListRawUC, ucc.producerTestListRawUC),
		ucc.RegisterProvider(InstanceTestListTraceUC, ucc.producerTestListTraceUC),
		ucc.RegisterProvider(InstanceTestListUC, ucc.producerTestListUC),

		ucc.RegisterProvider(InstanceTestSaveRawUC, ucc.producerTestSaveRawUC),
		ucc.RegisterProvider(InstanceTestSaveTraceUC, ucc.producerTestSaveTraceUC),
		ucc.RegisterProvider(InstanceTestSaveUC, ucc.producerTestSaveUC),

		ucc.RegisterProvider(InstanceTestDeleteRawUC, ucc.producerTestDeleteRawUC),
		ucc.RegisterProvider(InstanceTestDeleteTraceUC, ucc.producerTestDeleteTraceUC),
		ucc.RegisterProvider(InstanceTestDeleteUC, ucc.producerTestDeleteUC),

		ucc.RegisterProvider(InstanceTest2GetRawUC, ucc.producerTest2GetRawUC),
		ucc.RegisterProvider(InstanceTest2GetTraceUC, ucc.producerTest2GetTraceUC),
		ucc.RegisterProvider(InstanceTest2GetUC, ucc.producerTest2GetUC),

		ucc.RegisterProvider(InstanceTest2GetByCodeRawUC, ucc.producerTest2GetByCodeRawUC),
		ucc.RegisterProvider(InstanceTest2GetByCodeTraceUC, ucc.producerTest2GetByCodeTraceUC),
		ucc.RegisterProvider(InstanceTest2GetByCodeUC, ucc.producerTest2GetByCodeUC),

		ucc.RegisterProvider(InstanceTest2ListRawUC, ucc.producerTest2ListRawUC),
		ucc.RegisterProvider(InstanceTest2ListTraceUC, ucc.producerTest2ListTraceUC),
		ucc.RegisterProvider(InstanceTest2ListUC, ucc.producerTest2ListUC),

		ucc.RegisterProvider(InstanceTest2SaveRawUC, ucc.producerTest2SaveRawUC),
		ucc.RegisterProvider(InstanceTest2SaveTraceUC, ucc.producerTest2SaveTraceUC),
		ucc.RegisterProvider(InstanceTest2SaveUC, ucc.producerTest2SaveUC),

		ucc.RegisterProvider(InstanceTest2DeleteRawUC, ucc.producerTest2DeleteRawUC),
		ucc.RegisterProvider(InstanceTest2DeleteTraceUC, ucc.producerTest2DeleteTraceUC),
		ucc.RegisterProvider(InstanceTest2DeleteUC, ucc.producerTest2DeleteUC),
	)
	if err != nil {
		return errs.NewContainerError(ucc.GetName(), "container init: register producers failed", err)
	}

	return nil
}
