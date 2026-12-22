package container

import (
	"fmt"

	"github.com/ElfAstAhe/go-service-template/internal/example/domain"
	"github.com/ElfAstAhe/go-service-template/internal/example/repository"
	"github.com/ElfAstAhe/go-service-template/internal/example/repository/metrics"
	"github.com/ElfAstAhe/go-service-template/internal/example/repository/postgres"
	"github.com/ElfAstAhe/go-service-template/internal/example/repository/trace"
	"github.com/ElfAstAhe/go-service-template/pkg/container"
	"github.com/ElfAstAhe/go-service-template/pkg/db"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
)

func (rc *RepositoryContainer) producerTestRepository() (any, error) {
	errDecipherInst, err := container.GetInstance[db.ErrorDecipher](InstanceDBPgErrorDecipher)
	if err != nil {
		return nil, errs.NewContainerError(rc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceDBPgErrorDecipher), err)
	}
	execInst, err := container.GetInstance[db.Executor](InstanceDBPgExecutor)
	if err != nil {
		return nil, errs.NewContainerError(rc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceDBPgExecutor), err)
	}

	res, err := postgres.NewTestRepository(execInst, errDecipherInst)
	if err != nil {
		return nil, errs.NewContainerError(rc.GetName(), fmt.Sprintf("producer: create [%s] repo instance failed", InstanceTestRepo), err)
	}

	return res, nil
}

//goland:noinspection DuplicatedCode
func (rc *RepositoryContainer) producerTest2Repository() (any, error) {
	dbInst, err := container.GetInstance[db.DB](InstanceDBPg)
	if err != nil {
		return nil, errs.NewContainerError(rc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceDBPg), err)
	}
	errDecipherInst, err := container.GetInstance[db.ErrorDecipher](InstanceDBPgErrorDecipher)
	if err != nil {
		return nil, errs.NewContainerError(rc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceDBPgErrorDecipher), err)
	}
	execInst, err := container.GetInstance[db.Executor](InstanceDBPgExecutor)
	if err != nil {
		return nil, errs.NewContainerError(rc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceDBPgExecutor), err)
	}

	res, err := repository.NewTest2(dbInst.GetDriver(), execInst, errDecipherInst)
	if err != nil {
		return nil, errs.NewContainerError(rc.GetName(), fmt.Sprintf("producer: create [%s] repo instance failed", InstanceTestRepo), err)
	}

	return res, nil
}

func (rc *RepositoryContainer) producerTestMetrics() (any, error) {
	repoInst, err := container.GetInstance[domain.TestRepository](InstanceTestRepo)
	if err != nil {
		return nil, errs.NewContainerError(rc.GetName(), "provider: retrieve instance failed", err)
	}

	return metrics.NewTestRepository(repoInst), nil
}

func (rc *RepositoryContainer) producerTest2Metrics() (any, error) {
	repoInst, err := container.GetInstance[domain.Test2Repository](InstanceTest2Repo)
	if err != nil {
		return nil, errs.NewContainerError(rc.GetName(), "provider: retrieve instance failed", err)
	}

	return metrics.NewTest2Repository(repoInst), nil
}

func (rc *RepositoryContainer) producerTestTrace() (any, error) {
	metricsInst, err := container.GetInstance[domain.TestRepository](InstanceTestMetrics)
	if err != nil {
		return nil, errs.NewContainerError(rc.GetName(), "provider: retrieve instance failed", err)
	}

	return trace.NewTestRepository(metricsInst), nil
}

func (rc *RepositoryContainer) producerTest2Trace() (any, error) {
	metricsInst, err := container.GetInstance[domain.Test2Repository](InstanceTest2Metrics)
	if err != nil {
		return nil, errs.NewContainerError(rc.GetName(), "provider: retrieve instance failed", err)
	}
	res, err := trace.NewTest2Repository(metricsInst)
	if err != nil {
		return nil, errs.NewContainerError(rc.GetName(), fmt.Sprintf("provider: create [%s] repo instance failed", InstanceTest2Trace), err)
	}

	return res, nil
}
