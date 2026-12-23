package container

import (
	"context"
	"errors"
	"fmt"

	"github.com/ElfAstAhe/go-service-template/internal/example/config"
	"github.com/ElfAstAhe/go-service-template/pkg/container"
	"github.com/ElfAstAhe/go-service-template/pkg/db"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/infra/metrics"
	"github.com/ElfAstAhe/go-service-template/pkg/migration"
	"github.com/hellofresh/health-go/v5"
	healthPg "github.com/hellofresh/health-go/v5/checks/pgx5"
)

const (
	InstanceDBPg              string = "db-pg"
	InstanceDBPgErrorDecipher string = "db-pg-error-decipher"
	InstanceDBPgExecutor      string = "db-pg-executor"
	InstanceDBPgMigrator      string = "db-pg-migrator"
	InstanceTMPg              string = "tm-pg"
	InstanceTMPgOpts          string = "tm-pg-opts"
)

// PgContainer database connection and data migrations
type PgContainer struct {
	*container.BaseLazyContainer
}

var _ container.Container = (*PgContainer)(nil)
var _ container.LazyContainer = (*PgContainer)(nil)

func NewPgContainer(
	orchestrator container.Orchestrator,
) *PgContainer {
	return &PgContainer{
		BaseLazyContainer: container.NewBaseLazyContainer(
			container.WithLazyName(DBContainerName),
			container.WithLazyOrchestrator(orchestrator),
		),
	}
}

//goland:noinspection DuplicatedCode
func (pc *PgContainer) Init(initCtx context.Context) error {
	// add providers
	err := errors.Join(
		pc.RegisterProvider(InstanceDBPg, pc.producerDB),
		pc.RegisterProvider(InstanceDBPgErrorDecipher, pc.producerDBErrorDecipher),
		pc.RegisterProvider(InstanceDBPgExecutor, pc.producerDBExecutor),
		pc.RegisterProvider(InstanceDBPgMigrator, pc.producerDBMigrator),
		pc.RegisterProvider(InstanceTMPg, pc.producerTM),
		pc.RegisterProvider(InstanceTMPgOpts, pc.producerTMOpts),
	)
	if err != nil {
		return errs.NewContainerError(pc.GetName(), "container init: register producers failed", err)
	}
	// init db instance
	dbInst, err := container.GetInstance[db.DB](InstanceDBPg)
	if err != nil {
		return errs.NewContainerError(pc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceDBPg), err)
	}
	// check db connection
	err = dbInst.Ping(initCtx)
	if err != nil {
		return errs.NewContainerError(pc.GetName(), "container init: check db failed", err)
	}
	// init db metrics
	metrics.InitDBMetrics(dbInst)
	// data migration
	migratorInst, err := container.GetInstance[migration.Migrator](InstanceDBPgMigrator)
	if err != nil {
		return errs.NewContainerError(pc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceDBPgMigrator), err)
	}
	// migrate up
	err = migratorInst.Up(initCtx)
	if err != nil {
		return errs.NewContainerError(pc.GetName(), "container init: up migrator failed", err)
	}
	confInst, err := container.GetInstance[*config.Config](InstanceConfig)
	if err != nil {
		return errs.NewContainerError(pc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceConfig), err)
	}
	// db metrics
	healthInst, err := container.GetInstance[*health.Health](InstanceHealthMonitoring)
	if err != nil {
		return errs.NewContainerError(pc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceHealthMonitoring), err)
	}
	err = healthInst.Register(health.Config{
		Name:      dbInst.GetDriver(),
		Timeout:   confInst.DB.ConnTimeout,
		SkipOnErr: true,
		Check: healthPg.New(healthPg.Config{
			DSN: confInst.DB.DSN,
		}),
	})
	if err != nil {
		return errs.NewContainerError(pc.GetName(), "container init: register db health monitoring failed", err)
	}

	return nil
}
