package container

import (
	"fmt"

	"github.com/ElfAstAhe/go-service-template/internal/example/config"
	"github.com/ElfAstAhe/go-service-template/pkg/container"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/helper/jwt"
)

func (tc *ToolsContainer) producerJWTExtractor() (any, error) {
	confInst, err := container.GetInstance[*config.Config](InstanceConfig)
	if err != nil {
		return nil, errs.NewContainerError(tc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceConfig), err)
	}
	key, err := confInst.Auth.JWT.ResolveKey()
	if err != nil {
		return nil, errs.NewContainerError(tc.GetName(), "provider: resolve JWT key failed", err)
	}
	if len(confInst.App.AcceptTokenIssuers) == 0 {
		return nil, errs.NewContainerError(tc.GetName(), "provider: accept JWT issuers is empty", nil)
	}

	res, err := jwt.NewExtractor(
		key,
		confInst.Auth.JWT.SigningMethod,
		config.AppGroupName,
		confInst.App.AcceptTokenIssuers[0],
		confInst.Auth.JWT.Leeway,
	)
	if err != nil {
		return nil, errs.NewContainerError(tc.GetName(), fmt.Sprintf("producer: create %s failed", InstanceJWTExtractor), err)
	}

	return res, nil
}

func (tc *ToolsContainer) producerHTTPExtractor() (any, error) {
	jwtExtractorInst, err := container.GetInstance[jwt.TokenExtractor](InstanceJWTExtractor)
	if err != nil {
		return nil, errs.NewContainerError(tc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceJWTExtractor), err)
	}

	return jwt.NewHTTPExtractor(jwtExtractorInst, jwt.DefaultHTTPTokenPrefix), nil
}

func (tc *ToolsContainer) producerGRPCExtractor() (any, error) {
	jwtExtractorInst, err := container.GetInstance[jwt.TokenExtractor](InstanceJWTExtractor)
	if err != nil {
		return nil, errs.NewContainerError(tc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceJWTExtractor), err)
	}

	return jwt.NewGRPCExtractor(jwtExtractorInst, jwt.DefaultGRPCTokenPrefix), nil
}
