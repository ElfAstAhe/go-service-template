package container

import (
	"fmt"

	"github.com/ElfAstAhe/go-service-template/pkg/auth"
	"github.com/ElfAstAhe/go-service-template/pkg/container"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/helper/jwt"
)

func (ac *AuthContainer) providerJWTAuthenticator() (any, error) {
	jwtExtractorInst, err := container.GetInstance[jwt.TokenExtractor](InstanceJWTExtractor)
	if err != nil {
		return nil, errs.NewContainerError(ac.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", err), err)
	}

	res, err := auth.NewJWTAuthenticator(jwtExtractorInst)
	if err != nil {
		return nil, errs.NewContainerError(ac.GetName(), fmt.Sprintf("provider: create %s failed", InstanceJWTAuthenticator), err)
	}

	return res, nil
}
