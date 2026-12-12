package container

import (
	"github.com/ElfAstAhe/go-service-template/internal/example/domain"
	"github.com/ElfAstAhe/go-service-template/internal/example/usecase"
	"github.com/ElfAstAhe/go-service-template/pkg/container"
	"github.com/ElfAstAhe/go-service-template/pkg/db"
	pkgdom "github.com/ElfAstAhe/go-service-template/pkg/domain"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	pkguc "github.com/ElfAstAhe/go-service-template/pkg/usecase"
)

func (ucc *UseCaseContainer) providerUnitOfWork() (any, error) {
	tmInst, err := container.GetInstance[db.TransactionManager](InstanceTM)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), "provider: retrieve instance failed", err)
	}
	tmOptsInst, err := container.GetInstance[*db.TransactionOptions](InstanceTMOpts)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), "provider: retrieve instance failed", err)
	}

	return pkguc.NewUnitOfWork(tmInst, tmOptsInst), nil
}

//goland:noinspection DuplicatedCode
func (ucc *UseCaseContainer) providerTestGetUC() (any, error) {
	repoTest, err := container.GetInstance[domain.TestRepository](InstanceTestRepo)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), "provider: retrieve instance failed", err)
	}

	return usecase.NewTestGet(repoTest), nil
}

func (ucc *UseCaseContainer) providerTestGetByCodeUC() (any, error) {
	repoTest, err := container.GetInstance[domain.TestRepository](InstanceTestRepo)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), "provider: retrieve instance failed", err)
	}

	return usecase.NewTestGetByCode(repoTest), nil
}

func (ucc *UseCaseContainer) providerTestListUC() (any, error) {
	repoTest, err := container.GetInstance[domain.TestRepository](InstanceTestRepo)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), "provider: retrieve instance failed", err)
	}

	return usecase.NewTestListUseCase(repoTest), nil
}

//goland:noinspection DuplicatedCode
func (ucc *UseCaseContainer) providerTestSaveUC() (any, error) {
	uwInst, err := container.GetInstance[pkgdom.UnitOfWork](InstanceUnitOfWork)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), "provider: retrieve instance failed", err)
	}
	repoTest, err := container.GetInstance[domain.TestRepository](InstanceTestRepo)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), "provider: retrieve instance failed", err)
	}

	return usecase.NewTestSave(uwInst, repoTest), nil
}

//goland:noinspection DuplicatedCode
func (ucc *UseCaseContainer) providerTestDeleteUC() (any, error) {
	uwInst, err := container.GetInstance[pkgdom.UnitOfWork](InstanceUnitOfWork)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), "provider: retrieve instance failed", err)
	}
	repoTest, err := container.GetInstance[domain.TestRepository](InstanceTestRepo)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), "provider: retrieve instance failed", err)
	}

	return usecase.NewTestDeleteUseCase(uwInst, repoTest), nil
}

func (ucc *UseCaseContainer) providerTest2GetUC() (any, error) {
	repoInst, err := container.GetInstance[domain.Test2Repository](InstanceTest2Trace)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), "provider: retrieve instance failed", err)
	}

	return usecase.NewTest2Get(repoInst), nil
}

func (ucc *UseCaseContainer) providerTest2GetByCodeUC() (any, error) {
	repoInst, err := container.GetInstance[domain.Test2Repository](InstanceTest2Trace)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), "provider: retrieve instance failed", err)
	}

	return usecase.NewTest2GetByCode(repoInst), nil
}

func (ucc *UseCaseContainer) providerTest2ListUC() (any, error) {
	repoInst, err := container.GetInstance[domain.Test2Repository](InstanceTest2Trace)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), "provider: retrieve instance failed", err)
	}

	return usecase.NewTest2List(repoInst), nil
}

func (ucc *UseCaseContainer) providerTest2SaveUC() (any, error) {
	uwInst, err := container.GetInstance[pkgdom.UnitOfWork](InstanceUnitOfWork)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), "provider: retrieve instance failed", err)
	}
	repoInst, err := container.GetInstance[domain.Test2Repository](InstanceTest2Trace)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), "provider: retrieve instance failed", err)
	}

	return usecase.NewTest2Save(uwInst, repoInst), nil
}

func (ucc *UseCaseContainer) providerTest2DeleteUC() (any, error) {
	uwInst, err := container.GetInstance[pkgdom.UnitOfWork](InstanceUnitOfWork)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), "provider: retrieve instance failed", err)
	}
	repoInst, err := container.GetInstance[domain.Test2Repository](InstanceTest2Trace)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), "provider: retrieve instance failed", err)
	}

	return usecase.NewTest2Delete(uwInst, repoInst), nil
}
