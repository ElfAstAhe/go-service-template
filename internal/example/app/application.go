package app

import (
	"errors"

	"github.com/ElfAstAhe/go-service-template/internal/example/app/container"
	"github.com/ElfAstAhe/go-service-template/internal/example/config"
	pkgapp "github.com/ElfAstAhe/go-service-template/pkg/app"
	pkcontainer "github.com/ElfAstAhe/go-service-template/pkg/container"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
)

type Application struct {
	*pkgapp.BaseApplication
	conf *config.Config
}

var _ pkgapp.Application = (*Application)(nil)

func NewApplication(opts ...Option) (*Application, error) {
	// create instance
	res := &Application{}
	// setup
	for _, opt := range opts {
		opt(res)
	}
	orch := container.NewOrchestrator(res.conf)
	pkcontainer.SetDefaultOrchestrator(orch)

	// embed
	res.BaseApplication = pkgapp.NewBaseApplication(
		pkgapp.WithOrchestrator(orch),
		pkgapp.WithCloseTimeout(res.conf.App.CloseTimeout),
		pkgapp.WithStopTimeout(res.conf.App.StopTimeout),
	)
	// orchestrator and containers
	err := errors.Join(
		res.GetOrchestrator().Register(container.NewAppContainer(res.GetOrchestrator())),
		res.GetOrchestrator().Register(container.NewToolsContainer(res.GetOrchestrator())),
		res.GetOrchestrator().Register(container.NewInfraContainer(res.GetOrchestrator())),
		res.GetOrchestrator().Register(container.NewPgContainer(res.GetOrchestrator())),
		res.GetOrchestrator().Register(container.NewRepositoryContainer(res.GetOrchestrator())),
		res.GetOrchestrator().Register(container.NewUseCaseContainer(res.GetOrchestrator())),
		res.GetOrchestrator().Register(container.NewFacadeContainer(res.GetOrchestrator())),
		res.GetOrchestrator().Register(container.NewServiceContainer(res.GetOrchestrator())),
		res.GetOrchestrator().Register(container.NewHTTPContainer(res.GetOrchestrator())),
		res.GetOrchestrator().Register(container.NewGRPCContainer(res.GetOrchestrator())),
	)
	if err != nil {
		return nil, errs.NewCommonError("application create failed", err)
	}

	return res, nil
}

func (app *Application) Init() error {
	appCnt, err := app.GetOrchestrator().GetContainer(container.AppContainerName)
	if err != nil {
		return errs.NewCommonError("app init", err)
	}
	err = errors.Join(
		appCnt.RegisterInstance(container.InstanceApplication, app),
		appCnt.RegisterInstance(container.InstanceApplicationReadyz, app.IsReady),
		appCnt.RegisterInstance(container.InstanceApplicationLivez, app.IsAlive),
		appCnt.RegisterInstance(container.InstanceApplicationStartupz, app.IsStarted),
	)
	if err != nil {
		return errs.NewCommonError("app init", err)
	}

	return app.BaseApplication.Init()
}

func (app *Application) Run() error {
	pkgapp.PrintDefaultBanner(nil, config.AppName, config.AppVersion)

	return app.BaseApplication.Run()
}
