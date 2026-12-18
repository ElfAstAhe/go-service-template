package container

import (
	"context"
	"errors"

	"github.com/ElfAstAhe/go-service-template/pkg/container"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/infra/metrics"
)

const (
	InstanceTestRepo  string = "testRepo"
	InstanceTest2Repo string = "test2-repository"

	InstanceTestMetrics  string = "test-metrics-repo"
	InstanceTest2Metrics string = "test2-metrics-repo"

	InstanceTestTrace  string = "test-trace-repo"
	InstanceTest2Trace string = "test2-trace-repo"
)

type RepositoryContainer struct {
	*container.BaseLazyContainer
}

var _ container.Container = (*RepositoryContainer)(nil)
var _ container.LazyContainer = (*RepositoryContainer)(nil)

func NewRepositoryContainer(
	orchestrator container.Orchestrator,
) *RepositoryContainer {
	return &RepositoryContainer{
		BaseLazyContainer: container.NewBaseLazyContainer(
			container.WithLazyName(RepositoryContainerName),
			container.WithLazyOrchestrator(orchestrator),
		),
	}
}

//goland:noinspection DuplicatedCode
func (rc *RepositoryContainer) Init(ctx context.Context) error {
	err := errors.Join(
		rc.RegisterProvider(InstanceTestRepo, rc.producerTestRepository),
		rc.RegisterProvider(InstanceTest2Repo, rc.producerTest2Repository),
		rc.RegisterProvider(InstanceTestMetrics, rc.producerTestMetrics),
		rc.RegisterProvider(InstanceTest2Metrics, rc.producerTest2Metrics),
		rc.RegisterProvider(InstanceTestTrace, rc.producerTestTrace),
		rc.RegisterProvider(InstanceTest2Trace, rc.producerTest2Trace),
	)
	if err != nil {
		return errs.NewContainerError(rc.GetName(), "container init: register providers failed", err)
	}

	metrics.InitRepositoryMetrics()

	return nil
}
