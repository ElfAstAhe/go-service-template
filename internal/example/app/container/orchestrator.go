package container

import (
	"context"
	"errors"

	_ "expvar"

	"github.com/ElfAstAhe/go-service-template/internal/example/config"
	"github.com/ElfAstAhe/go-service-template/pkg/container"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
)

type Orchestrator struct {
	*container.BaseOrchestrator
	conf *config.Config
}

var _ container.Orchestrator = (*Orchestrator)(nil)

func NewOrchestrator(
	conf *config.Config,
) *Orchestrator {
	return &Orchestrator{
		BaseOrchestrator: container.NewBaseOrchestrator(),
		conf:             conf,
	}
}

func (o *Orchestrator) Init(ctx context.Context) error {
	appCnt, err := o.GetContainer(AppContainerName)
	if err != nil {
		return errs.NewContainerError(OrchestratorName, "init failed", err)
	}
	err = errors.Join(
		appCnt.RegisterInstance(InstanceConfig, o.conf),
	)
	if err != nil {
		return errs.NewContainerError(OrchestratorName, "init failed", err)
	}

	return o.BaseOrchestrator.Init(ctx)
}
