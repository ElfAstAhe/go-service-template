package container

import (
	"fmt"

	"github.com/ElfAstAhe/go-service-template/internal/example/config"
	_ "github.com/ElfAstAhe/go-service-template/migrations/example"
	"github.com/ElfAstAhe/go-service-template/pkg/container"
	"github.com/ElfAstAhe/go-service-template/pkg/db"
	"github.com/ElfAstAhe/go-service-template/pkg/db/postgres"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/migration/goose"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func (pc *PgContainer) producerDB() (any, error) {
	confInst, err := container.GetInstance[*config.Config](InstanceConfig)
	if err != nil {
		return nil, errs.NewContainerError(pc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceConfig), err)
	}
	res, err := postgres.New(
		postgres.WithDriverName(confInst.DB.Driver),
		postgres.WithApplicationName(confInst.App.NodeName),
		postgres.WithDSN(confInst.DB.DSN),
		postgres.WithConnectTimeout(confInst.DB.ConnTimeout),
		postgres.WithConnectionMaxIdleLifeTime(confInst.DB.ConnMaxIdleLifetime),
		postgres.WithConnectionMaxLifeTime(confInst.DB.ConnMaxLifetime),
		postgres.WithMaxIdleConnections(confInst.DB.MaxIdleConns),
		postgres.WithMaxOpenConnections(confInst.DB.MaxOpenConns),
	)
	if err != nil {
		return nil, errs.NewContainerError(pc.GetName(), fmt.Sprintf("producer: create %s instance failed", InstanceDBPg), err)
	}

	return res, nil
}

func (pc *PgContainer) producerDBErrorDecipher() (any, error) {
	dbInst, err := container.GetInstance[db.DB](InstanceDBPg)
	if err != nil {
		return nil, errs.NewContainerError(pc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceDBPg), err)
	}
	edInst, ok := dbInst.(db.ErrorDecipher)
	if !ok {
		return nil, errs.NewContainerError(pc.GetName(), fmt.Sprintf("producer: db is not ErrorDecipher interface, create %s instance failed", InstanceDBPgErrorDecipher), err)
	}

	return edInst, nil
}

func (pc *PgContainer) producerDBExecutor() (any, error) {
	dbInst, err := container.GetInstance[db.DB](InstanceDBPg)
	if err != nil {
		return nil, errs.NewContainerError(pc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceDBPg), err)
	}
	execInst, ok := dbInst.(db.Executor)
	if !ok {
		return nil, errs.NewContainerError(pc.GetName(), fmt.Sprintf("producer: db is not Executor interface, create %s instance failed", InstanceDBPgExecutor), err)
	}

	return execInst, nil
}

func (pc *PgContainer) producerDBMigrator() (any, error) {
	dbInst, err := container.GetInstance[db.DB](InstanceDBPg)
	if err != nil {
		return nil, errs.NewContainerError(pc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceDBPg), err)
	}
	res, err := goose.NewDBMigrator(dbInst)
	if err != nil {
		return nil, errs.NewContainerError(pc.GetName(), fmt.Sprintf("producer: create %s instance failed", InstanceDBPgMigrator), err)
	}
	err = res.Initialize()
	if err != nil {
		return nil, errs.NewContainerError(pc.GetName(), fmt.Sprintf("producer: initialize %s instance failed", InstanceDBPgMigrator), err)
	}

	return res, nil
}

//goland:noinspection DuplicatedCode
func (pc *PgContainer) producerTM() (any, error) {
	dbInst, err := container.GetInstance[db.DB](InstanceDBPg)
	if err != nil {
		return nil, errs.NewContainerError(pc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceDBPg), err)
	}

	return db.NewTxManager(dbInst), nil
}

func (pc *PgContainer) producerTMOpts() (any, error) {
	return &db.TransactionOptions{
		Isolation: db.LevelReadCommitted,
		ReadOnly:  false,
	}, nil
}
