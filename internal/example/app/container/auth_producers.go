package container

import (
	"fmt"

	"github.com/ElfAstAhe/go-service-template/pkg/auth"
	"github.com/ElfAstAhe/go-service-template/pkg/container"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/helper/jwt"
	pkggrpcauth "github.com/ElfAstAhe/go-service-template/pkg/transport/grpc/auth"
	pkghttpauth "github.com/ElfAstAhe/go-service-template/pkg/transport/http/auth"
)

func (ac *AuthContainer) producerJWTAuthenticator() (any, error) {
	jwtExtractorInst, err := container.GetInstance[jwt.TokenExtractor](InstanceJWTExtractor)
	if err != nil {
		return nil, errs.NewContainerError(ac.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceJWTExtractor), err)
	}

	res, err := auth.NewJWTAuthenticator(jwtExtractorInst)
	if err != nil {
		return nil, errs.NewContainerError(ac.GetName(), fmt.Sprintf("producer: create %s failed", InstanceJWTAuthenticator), err)
	}

	return res, nil
}

//goland:noinspection DuplicatedCode
func (ac *AuthContainer) producerHTTPJWTAuthProvider() (any, error) {
	httpExtractorInst, err := container.GetInstance[*jwt.HTTPExtractor](InstanceHTTPExtractor)
	if err != nil {
		return nil, errs.NewContainerError(ac.GetName(), fmt.Sprintf("provider: retrieve %s failed", InstanceHTTPExtractor), err)
	}
	jwtAuthenticatorInst, err := container.GetInstance[auth.Authenticator](InstanceJWTAuthenticator)
	if err != nil {
		return nil, errs.NewContainerError(ac.GetName(), fmt.Sprintf("provider: retrieve %s failed", InstanceJWTAuthenticator), err)
	}

	res, err := pkghttpauth.NewHTTPAuthProvider(
		"jwt",
		pkghttpauth.NewHTTPJWTExtractor(
			httpExtractorInst,
			auth.DefaultHeaderName,
			auth.DefaultCookieName,
		),
		jwtAuthenticatorInst,
	)
	if err != nil {
		return nil, errs.NewContainerError(ac.GetName(), fmt.Sprintf("producer: create %s failed", InstanceHTTPJWTAuthProvider), err)
	}

	return res, nil
}

//goland:noinspection DuplicatedCode
func (ac *AuthContainer) producerGRPCJWTAuthProvider() (any, error) {
	grpcExtractorInst, err := container.GetInstance[*jwt.GRPCExtractor](InstanceGRPCExtractor)
	if err != nil {
		return nil, errs.NewContainerError(ac.GetName(), fmt.Sprintf("provider: retrieve %s failed", InstanceGRPCExtractor), err)
	}
	jwtAuthenticatorInst, err := container.GetInstance[auth.Authenticator](InstanceJWTAuthenticator)
	if err != nil {
		return nil, errs.NewContainerError(ac.GetName(), fmt.Sprintf("provider: retrieve %s failed", InstanceJWTAuthenticator), err)
	}

	res, err := pkggrpcauth.NewGRPCAuthProvider(
		"jwt",
		pkggrpcauth.NewGRPCJWTExtractor(
			grpcExtractorInst,
			auth.DefaultMetadataName,
		),
		jwtAuthenticatorInst,
	)
	if err != nil {
		return nil, errs.NewContainerError(ac.GetName(), fmt.Sprintf("producer: create %s failed", InstanceGRPCJWTAuthProvider), err)
	}

	return res, nil
}
