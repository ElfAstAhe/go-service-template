package container

import (
	"fmt"

	"github.com/ElfAstAhe/go-service-template/internal/example/config"
	"github.com/ElfAstAhe/go-service-template/pkg/container"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/hellofresh/health-go/v5"
)

func (ic *InfraContainer) producerHealthMonitoring() (any, error) {
	confInst, err := container.GetInstance[*config.Config](InstanceConfig)
	if err != nil {
		return nil, errs.NewContainerError(ic.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceConfig), err)
	}

	res, err := health.New(
		health.WithSystemInfo(),
		health.WithComponent(health.Component{
			Name:    confInst.App.NodeName,
			Version: config.AppVersion,
		}),
	)
	if err != nil {
		return nil, errs.NewContainerError(ic.GetName(), fmt.Sprintf("producer: initialize %s instance failed", InstanceHealthMonitoring), err)
	}

	return res, nil
}
