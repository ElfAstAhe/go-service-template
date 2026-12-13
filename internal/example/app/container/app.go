package container

import (
	"context"

	"github.com/ElfAstAhe/go-service-template/pkg/container"
)

const (
	InstanceApplication         string = "application"
	InstanceApplicationReadyz   string = "application-readyz"
	InstanceApplicationLivez    string = "application-livez"
	InstanceApplicationStartupz string = "application-startupz"
	InstanceConfig              string = "config"
)

type AppContainer struct {
	*container.BaseContainer
}

var _ container.Container = (*AppContainer)(nil)

func NewAppContainer(
	orchestrator container.Orchestrator,
) *AppContainer {
	return &AppContainer{
		BaseContainer: container.NewBaseContainer(
			container.WithName(AppContainerName),
			container.WithOrchestrator(orchestrator),
		),
	}
}

func (ac *AppContainer) Init(ctx context.Context) error {
	return nil
}

func (ac *AppContainer) Close(ctx context.Context) error {
	return nil
}
