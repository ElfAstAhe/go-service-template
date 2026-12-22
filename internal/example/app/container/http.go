package container

import (
	"context"
	"errors"

	"github.com/ElfAstAhe/go-service-template/pkg/container"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/infra/metrics"
)

const (
	InstanceHTTPNonSecurePaths   string = "non-secure-paths"
	InstanceHTTPSecurePaths      string = "secure-paths"
	InstanceHTTPAuthProviders    string = "http-auth-providers"
	InstanceHTTPChiRouterOptions string = "chi-router-options"
	InstanceHTTPChiRouter        string = "http-chi-router"
	InstanceHTTPRunner           string = "http-runner"
)

type HTTPContainer struct {
	*container.BaseLazyContainer
}

var _ container.Container = (*HTTPContainer)(nil)
var _ container.LazyContainer = (*HTTPContainer)(nil)

func NewHTTPContainer(
	orchestrator container.Orchestrator,
) *HTTPContainer {
	return &HTTPContainer{
		BaseLazyContainer: container.NewBaseLazyContainer(
			container.WithLazyName(HTTPContainerName),
			container.WithLazyOrchestrator(orchestrator),
		),
	}
}

func (hc *HTTPContainer) Init(initCtx context.Context) error {
	err := errors.Join(
		hc.RegisterProvider(InstanceHTTPNonSecurePaths, hc.producerNonSecurePaths),
		hc.RegisterProvider(InstanceHTTPSecurePaths, hc.producerSecurePaths),
		hc.RegisterProvider(InstanceHTTPAuthProviders, hc.producerAuthProviders),
		hc.RegisterProvider(InstanceHTTPChiRouterOptions, hc.producerChiRouterOptions),
		hc.RegisterProvider(InstanceHTTPChiRouter, hc.producerChiRouter),
		hc.RegisterProvider(InstanceHTTPRunner, hc.producerHTTPRunner),
	)
	if err != nil {
		return errs.NewContainerError(hc.GetName(), "container init: register providers failed", err)
	}

	metrics.InitHTTPMetrics()

	return nil
}
