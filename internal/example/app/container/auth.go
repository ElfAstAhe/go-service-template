package container

import (
	"context"
	"errors"

	"github.com/ElfAstAhe/go-service-template/pkg/container"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
)

const (
	InstanceJWTAuthenticator    string = "jwt-authenticator"
	InstanceHTTPJWTAuthProvider string = "http-jwt-auth-provider"
	InstanceGRPCJWTAuthProvider string = "grpc-jwt-auth-provider"
)

type AuthContainer struct {
	*container.BaseLazyContainer
}

var _ container.Container = (*AuthContainer)(nil)
var _ container.LazyContainer = (*AuthContainer)(nil)

func NewAuthContainer(
	orchestrator container.Orchestrator,
) *AuthContainer {
	return &AuthContainer{
		BaseLazyContainer: container.NewBaseLazyContainer(
			container.WithLazyName(AuthContainerName),
			container.WithLazyOrchestrator(orchestrator),
		),
	}
}

func (ac *AuthContainer) Init(ctx context.Context) error {
	err := errors.Join(
		ac.RegisterProvider(InstanceJWTAuthenticator, ac.producerJWTAuthenticator),
		ac.RegisterProvider(InstanceHTTPJWTAuthProvider, ac.producerHTTPJWTAuthProvider),
		ac.RegisterProvider(InstanceGRPCJWTAuthProvider, ac.producerGRPCJWTAuthProvider),
	)
	if err != nil {
		return errs.NewContainerError(ac.GetName(), "container init: register providers failed", err)
	}

	return nil
}
