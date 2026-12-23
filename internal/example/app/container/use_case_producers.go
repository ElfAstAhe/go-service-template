package container

import (
	"fmt"

	"github.com/ElfAstAhe/go-service-template/internal/example/domain"
	"github.com/ElfAstAhe/go-service-template/internal/example/usecase"
	"github.com/ElfAstAhe/go-service-template/internal/example/usecase/trace"
	"github.com/ElfAstAhe/go-service-template/pkg/container"
	"github.com/ElfAstAhe/go-service-template/pkg/db"
	pkgdom "github.com/ElfAstAhe/go-service-template/pkg/domain"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	pkguc "github.com/ElfAstAhe/go-service-template/pkg/usecase"
)

//goland:noinspection DuplicatedCode
func (ucc *UseCaseContainer) producerUnitOfWork() (any, error) {
	tmInst, err := container.GetInstance[db.TransactionManager](InstanceTMPg)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceTMPg), err)
	}
	tmOptsInst, err := container.GetInstance[*db.TransactionOptions](InstanceTMPgOpts)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceTMPgOpts), err)
	}

	res, err := pkguc.NewUnitOfWork(tmInst, tmOptsInst)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("producer: create [%s] instance failed", InstanceUnitOfWork), err)
	}

	return res, nil
}

//goland:noinspection DuplicatedCode
func (ucc *UseCaseContainer) producerTestGetRawUC() (any, error) {
	repoTest, err := container.GetInstance[domain.TestRepository](InstanceTestRepo)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceTestRepo), err)
	}

	res, err := usecase.NewTestGet(repoTest)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("producer: create [%s] instance failed", InstanceTestGetRawUC), err)
	}

	return res, nil
}

func (ucc *UseCaseContainer) producerTestGetTraceUC() (any, error) {
	rawUCInst, err := container.GetInstance[usecase.TestGet](InstanceTestGetRawUC)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceTestGetRawUC), err)
	}

	res, err := trace.NewTestGetUseCase("TestGetUseCase", rawUCInst)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("producer: create [%s] instance failed", InstanceTestGetTraceUC), err)
	}

	return res, nil
}

// producerTestGetUC финальная сборка usecase.TestGet
func (ucc *UseCaseContainer) producerTestGetUC() (any, error) {
	traceUCInst, err := container.GetInstance[usecase.TestGet](InstanceTestGetTraceUC)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceTestGetTraceUC), err)
	}

	return traceUCInst, nil
}

//goland:noinspection DuplicatedCode
func (ucc *UseCaseContainer) producerTestGetByCodeRawUC() (any, error) {
	repoTest, err := container.GetInstance[domain.TestRepository](InstanceTestRepo)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceTestRepo), err)
	}

	res, err := usecase.NewTestGetByCode(repoTest)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("producer: create [%s] instance failed", InstanceTestGetByCodeRawUC), err)
	}

	return res, nil
}

func (ucc *UseCaseContainer) producerTestGetByCodeTraceUC() (any, error) {
	rawUCInst, err := container.GetInstance[usecase.TestGetByCode](InstanceTestGetByCodeRawUC)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceTestGetByCodeRawUC), err)
	}

	res, err := trace.NewTestGetByCodeUseCase("TestGetByCodeUseCase", rawUCInst)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("producer: create [%s] repo instance failed", InstanceTestGetByCodeTraceUC), err)
	}

	return res, nil
}

// producerTestGetByCodeUC финальная сборка usecase.TestGetByCode
func (ucc *UseCaseContainer) producerTestGetByCodeUC() (any, error) {
	traceUCInst, err := container.GetInstance[usecase.TestGetByCode](InstanceTestGetByCodeTraceUC)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceTestGetByCodeTraceUC), err)
	}

	return traceUCInst, nil
}

//goland:noinspection DuplicatedCode
func (ucc *UseCaseContainer) producerTestListRawUC() (any, error) {
	repoTest, err := container.GetInstance[domain.TestRepository](InstanceTestRepo)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceTestRepo), err)
	}

	res, err := usecase.NewTestList(repoTest)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("producer: create [%s] instance failed", InstanceTestListRawUC), err)
	}

	return res, nil
}

func (ucc *UseCaseContainer) producerTestListTraceUC() (any, error) {
	rawUCInst, err := container.GetInstance[usecase.TestList](InstanceTestListRawUC)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceTestListRawUC), err)
	}

	res, err := trace.NewTestListUseCase("TestListUseCase", rawUCInst)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("producer: create [%s] instance failed", InstanceTestListTraceUC), err)
	}

	return res, nil
}

// producerTestListUC финальная сборка usecase.TestList
func (ucc *UseCaseContainer) producerTestListUC() (any, error) {
	traceUCInst, err := container.GetInstance[usecase.TestList](InstanceTestListTraceUC)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceTestListTraceUC), err)
	}

	return traceUCInst, nil
}

//goland:noinspection DuplicatedCode
func (ucc *UseCaseContainer) producerTestSaveRawUC() (any, error) {
	uwInst, err := container.GetInstance[pkgdom.UnitOfWork](InstanceUnitOfWork)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceUnitOfWork), err)
	}
	repoTest, err := container.GetInstance[domain.TestRepository](InstanceTestRepo)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceTestRepo), err)
	}

	res, err := usecase.NewTestSave(uwInst, repoTest)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("producer: create [%s] instance failed", InstanceTestSaveRawUC), err)
	}

	return res, nil
}

func (ucc *UseCaseContainer) producerTestSaveTraceUC() (any, error) {
	rawUCInst, err := container.GetInstance[usecase.TestSave](InstanceTestSaveRawUC)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceTestSaveRawUC), err)
	}

	res, err := trace.NewTestSaveUseCase("TestSaveUseCase", rawUCInst)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("producer: create [%s] instance failed", InstanceTestSaveTraceUC), err)
	}

	return res, nil
}

// producerTestSaveUC финальная сборка usecase.TestSave
func (ucc *UseCaseContainer) producerTestSaveUC() (any, error) {
	traceUCInst, err := container.GetInstance[usecase.TestSave](InstanceTestSaveTraceUC)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceTestSaveTraceUC), err)
	}

	return traceUCInst, nil
}

//goland:noinspection DuplicatedCode
func (ucc *UseCaseContainer) producerTestDeleteRawUC() (any, error) {
	uwInst, err := container.GetInstance[pkgdom.UnitOfWork](InstanceUnitOfWork)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceUnitOfWork), err)
	}
	repoTest, err := container.GetInstance[domain.TestRepository](InstanceTestRepo)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceTestRepo), err)
	}

	res, err := usecase.NewTestDelete(uwInst, repoTest)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("producer: create [%s] instance failed", InstanceTestDeleteRawUC), err)
	}

	return res, nil
}

func (ucc *UseCaseContainer) producerTestDeleteTraceUC() (any, error) {
	rawUCInst, err := container.GetInstance[usecase.TestDelete](InstanceTestDeleteRawUC)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceTestDeleteRawUC), err)
	}

	res, err := trace.NewTestDeleteUseCase("TestDeleteUseCase", rawUCInst)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("producer: create [%s] instance failed", InstanceTestDeleteTraceUC), err)
	}

	return res, nil
}

// producerTestDeleteUC финальная сборка usecase.TestDelete
func (ucc *UseCaseContainer) producerTestDeleteUC() (any, error) {
	traceUCInst, err := container.GetInstance[usecase.TestDelete](InstanceTestDeleteTraceUC)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceTestDeleteTraceUC), err)
	}

	return traceUCInst, nil
}

func (ucc *UseCaseContainer) producerTest2GetRawUC() (any, error) {
	repoInst, err := container.GetInstance[domain.Test2Repository](InstanceTest2Trace)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceTestRepo), err)
	}

	res, err := usecase.NewTest2Get(repoInst)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("producer: create [%s] instance failed", InstanceTest2GetRawUC), err)
	}

	return res, nil
}

func (ucc *UseCaseContainer) producerTest2GetTraceUC() (any, error) {
	rawUCInst, err := container.GetInstance[usecase.Test2Get](InstanceTest2GetRawUC)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceTest2GetRawUC), err)
	}

	res, err := trace.NewTest2GetUseCase("Test2GetUseCase", rawUCInst)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("producer: create [%s] instance failed", InstanceTest2GetTraceUC), err)
	}

	return res, nil
}

// producerTest2GetUC финальная сборка usecase.Test2Get
func (ucc *UseCaseContainer) producerTest2GetUC() (any, error) {
	traceUCInst, err := container.GetInstance[usecase.Test2Get](InstanceTest2GetTraceUC)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceTest2GetTraceUC), err)
	}

	return traceUCInst, nil
}

func (ucc *UseCaseContainer) producerTest2GetByCodeRawUC() (any, error) {
	repo2Inst, err := container.GetInstance[domain.Test2Repository](InstanceTest2Repo)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceTest2Repo), err)
	}

	res, err := usecase.NewTest2GetByCode(repo2Inst)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("producer: create [%s] instance failed", InstanceTest2GetByCodeRawUC), err)
	}

	return res, nil
}

func (ucc *UseCaseContainer) producerTest2GetByCodeTraceUC() (any, error) {
	rawUCInst, err := container.GetInstance[usecase.Test2GetByCode](InstanceTest2GetByCodeRawUC)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceTest2GetByCodeRawUC), err)
	}

	res, err := trace.NewTest2GetByCodeUseCase("Test2GetByCodeUseCase", rawUCInst)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("producer: create [%s] instance failed", InstanceTest2GetByCodeTraceUC), err)
	}

	return res, nil
}

// producerTest2GetByCodeUC финальная сборка usecase.Test2GetByCode
func (ucc *UseCaseContainer) producerTest2GetByCodeUC() (any, error) {
	traceUCInst, err := container.GetInstance[usecase.Test2GetByCode](InstanceTest2GetByCodeTraceUC)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceTest2GetByCodeTraceUC), err)
	}

	return traceUCInst, nil
}

func (ucc *UseCaseContainer) producerTest2ListRawUC() (any, error) {
	repo2Inst, err := container.GetInstance[domain.Test2Repository](InstanceTest2Repo)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceTest2Repo), err)
	}

	res, err := usecase.NewTest2List(repo2Inst)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("producer: create [%s] instance failed", InstanceTest2ListRawUC), err)
	}

	return res, nil
}

func (ucc *UseCaseContainer) producerTest2ListTraceUC() (any, error) {
	rawUCInst, err := container.GetInstance[usecase.Test2List](InstanceTest2ListRawUC)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceTest2ListRawUC), err)
	}

	res, err := trace.NewTest2ListUseCase("Test2ListUseCase", rawUCInst)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("producer: create [%s] instance failed", InstanceTest2ListTraceUC), err)
	}

	return res, nil
}

// producerTest2ListUC финальная сборка usecase.Test2List
func (ucc *UseCaseContainer) producerTest2ListUC() (any, error) {
	traceUCInst, err := container.GetInstance[usecase.Test2List](InstanceTest2ListTraceUC)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceTest2ListTraceUC), err)
	}

	return traceUCInst, nil
}

//goland:noinspection DuplicatedCode
func (ucc *UseCaseContainer) producerTest2SaveRawUC() (any, error) {
	uwInst, err := container.GetInstance[pkgdom.UnitOfWork](InstanceUnitOfWork)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceUnitOfWork), err)
	}
	repoInst, err := container.GetInstance[domain.Test2Repository](InstanceTest2Repo)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceTest2Repo), err)
	}

	res, err := usecase.NewTest2Save(uwInst, repoInst)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("producer: create [%s] instance failed", InstanceTest2SaveRawUC), err)
	}

	return res, nil
}

func (ucc *UseCaseContainer) producerTest2SaveTraceUC() (any, error) {
	rawUCInst, err := container.GetInstance[usecase.Test2Save](InstanceTest2SaveRawUC)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceTest2SaveRawUC), err)
	}

	res, err := trace.NewTest2SaveUseCase("Test2SaveUseCase", rawUCInst)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("producer: create [%s] instance failed", InstanceTest2SaveTraceUC), err)
	}

	return res, nil
}

// producerTest2SaveUC финальная сборка usecase.Test2Save
func (ucc *UseCaseContainer) producerTest2SaveUC() (any, error) {
	traceUCInst, err := container.GetInstance[usecase.Test2Save](InstanceTest2SaveTraceUC)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("provider: create [%s] instance failed", InstanceTest2SaveTraceUC), err)
	}

	return traceUCInst, nil
}

func (ucc *UseCaseContainer) producerTest2DeleteRawUC() (any, error) {
	uwInst, err := container.GetInstance[pkgdom.UnitOfWork](InstanceUnitOfWork)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceUnitOfWork), err)
	}
	repoInst, err := container.GetInstance[domain.Test2Repository](InstanceTest2Repo)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceTest2Repo), err)
	}

	res, err := usecase.NewTest2Delete(uwInst, repoInst)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("producer: create [%s] instance failed", InstanceTest2DeleteRawUC), err)
	}

	return res, nil
}

func (ucc *UseCaseContainer) producerTest2DeleteTraceUC() (any, error) {
	rawUCInst, err := container.GetInstance[usecase.Test2Delete](InstanceTest2DeleteRawUC)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("provider: create [%s] instance failed", InstanceTest2DeleteRawUC), err)
	}

	res, err := trace.NewTest2DeleteUseCase("Test2DeleteUseCase", rawUCInst)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("producer: create [%s] instance failed", InstanceTest2DeleteTraceUC), err)
	}

	return res, nil
}

func (ucc *UseCaseContainer) producerTest2DeleteUC() (any, error) {
	traceUCInst, err := container.GetInstance[usecase.Test2Delete](InstanceTest2DeleteTraceUC)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("provider: create [%s] instance failed", InstanceTest2DeleteTraceUC), err)
	}

	return traceUCInst, nil
}
