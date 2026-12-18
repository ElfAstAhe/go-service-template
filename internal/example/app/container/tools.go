package container

import (
	"context"
	"errors"

	"github.com/ElfAstAhe/go-service-template/pkg/container"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
)

const (
	InstanceJWTExtractor  string = "JWT-extractor"
	InstanceHTTPExtractor string = "HTTP-extractor"
	InstanceGRPCExtractor string = "GRPC-extractor"
)

// ToolsContainer utils and helpers instances
type ToolsContainer struct {
	*container.BaseLazyContainer
}

var _ container.Container = (*ToolsContainer)(nil)
var _ container.LazyContainer = (*ToolsContainer)(nil)

func NewToolsContainer(
	orchestrator container.Orchestrator,
) *ToolsContainer {
	return &ToolsContainer{
		BaseLazyContainer: container.NewBaseLazyContainer(
			container.WithLazyName(ToolsContainerName),
			container.WithLazyOrchestrator(orchestrator),
		),
	}
}

func (tc *ToolsContainer) Init(ctx context.Context) error {
	// add providers
	err := errors.Join(
		tc.RegisterProvider(InstanceJWTExtractor, tc.producerJWTExtractor),
		tc.RegisterProvider(InstanceHTTPExtractor, tc.producerHTTPExtractor),
		tc.RegisterProvider(InstanceGRPCExtractor, tc.producerGRPCExtractor),
	)
	if err != nil {
		return errs.NewContainerError(tc.GetName(), "container init: register providers failed", err)
	}

	return nil
}
