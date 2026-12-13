package container

import (
	"fmt"

	"github.com/ElfAstAhe/go-service-template/pkg/auth"
	"github.com/ElfAstAhe/go-service-template/pkg/container"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/helper/jwt"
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
		return nil, errs.NewContainerError(ac.GetName(), fmt.Sprintf("producer: create %s failed", InstanceJWTAuthenticator), err)
	}

	return res, nil
}
