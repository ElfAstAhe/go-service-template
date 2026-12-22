package container

import (
	"fmt"

	"github.com/ElfAstAhe/go-service-template/internal/example/facade"
	"github.com/ElfAstAhe/go-service-template/internal/example/facade/rbac"
	"github.com/ElfAstAhe/go-service-template/internal/example/usecase"
	"github.com/ElfAstAhe/go-service-template/pkg/container"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
)

//goland:noinspection DuplicatedCode
func (fc *FacadeContainer) producerTestFacade() (any, error) {
	getUC, err := container.GetInstance[usecase.TestGetUseCase](InstanceTestGetUC)
	if err != nil {
		return nil, errs.NewContainerError(fc.GetName(), "provider: retrieve instance failed", err)
	}
	getByCodeUC, err := container.GetInstance[usecase.TestGetByCodeUseCase](InstanceTestGetByCodeUC)
	if err != nil {
		return nil, errs.NewContainerError(fc.GetName(), "provider: retrieve instance failed", err)
	}
	listUC, err := container.GetInstance[usecase.TestListUseCase](InstanceTestListUC)
	if err != nil {
		return nil, errs.NewContainerError(fc.GetName(), "provider: retrieve instance failed", err)
	}
	saveUC, err := container.GetInstance[usecase.TestSaveUseCase](InstanceTestSaveUC)
	if err != nil {
		return nil, errs.NewContainerError(fc.GetName(), "provider: retrieve instance failed", err)
	}
	deleteUC, err := container.GetInstance[usecase.TestDeleteUseCase](InstanceTestDeleteUC)
	if err != nil {
		return nil, errs.NewContainerError(fc.GetName(), "provider: retrieve instance failed", err)
	}

	return facade.NewTest(getUC, getByCodeUC, listUC, saveUC, deleteUC), nil
}

//goland:noinspection DuplicatedCode
func (fc *FacadeContainer) producerTest2Facade() (any, error) {
	getUC, err := container.GetInstance[usecase.Test2GetUseCase](InstanceTest2GetUC)
	if err != nil {
		return nil, errs.NewContainerError(fc.GetName(), "provider: retrieve instance failed", err)
	}
	getByCodeUC, err := container.GetInstance[usecase.Test2GetByCodeUseCase](InstanceTest2GetByCodeUC)
	if err != nil {
		return nil, errs.NewContainerError(fc.GetName(), "provider: retrieve instance failed", err)
	}
	listUC, err := container.GetInstance[usecase.Test2ListUseCase](InstanceTest2ListUC)
	if err != nil {
		return nil, errs.NewContainerError(fc.GetName(), "provider: retrieve instance failed", err)
	}
	saveUC, err := container.GetInstance[usecase.Test2SaveUseCase](InstanceTest2SaveUC)
	if err != nil {
		return nil, errs.NewContainerError(fc.GetName(), "provider: retrieve instance failed", err)
	}
	deleteUC, err := container.GetInstance[usecase.Test2DeleteUseCase](InstanceTest2DeleteUC)
	if err != nil {
		return nil, errs.NewContainerError(fc.GetName(), "provider: retrieve instance failed", err)
	}

	return facade.NewTest2(getUC, getByCodeUC, listUC, saveUC, deleteUC), nil
}

func (fc *FacadeContainer) producerTest2FacadeRBAC() (any, error) {
	test2Inst, err := container.GetInstance[facade.Test2Facade](InstanceTest2Facade)
	if err != nil {
		return nil, errs.NewContainerError(fc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceTest2Facade), err)
	}

	return rbac.NewTest2(test2Inst), nil
}
