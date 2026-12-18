package main

import (
	"os"

	"github.com/ElfAstAhe/go-service-template/internal/example/app"
	"github.com/ElfAstAhe/go-service-template/internal/example/config"
	pkgapp "github.com/ElfAstAhe/go-service-template/pkg/app"
)

// @title           Example Service API
// @version         1.0
// @description     Тестовый сервис
// @termsOfService  Free use

// @contact.name   API Support
// @contact.url    https://github.com/ElfAstAhe/go-service-template
// @contact.email  elf.ast.ahe@gmail.com

// @license.name  Apache 2.0
// @license.url   http://www.apache.org

// @BasePath  /
//
//goland:noinspection GoUnhandledErrorResult
func main() {
	pkgapp.PrintDefaultBanner(nil, config.AppName, config.AppVersion)
	if err := pkgapp.Bootstrap(
		config.Load,
		app.BuildAppLoggerOptions,
		func(conf *config.Config) (pkgapp.Application, error) {
			return app.NewApplication(app.WithConfig(conf))
		},
	); err != nil {
		os.Exit(1)
	}
}

// оставляем для back up
//func main2() {
//	// 0. Init startup logger
//	err := pkglog.Init(pkglogzap.BuildStartUpOptions()...)
//	if err != nil {
//		panic(err)
//	}
//	startUpLog := pkglog.GetLogger("main")
//
//	// 1. Load configuration
//	startUpLog.Info("init config")
//	conf, err := config.Load()
//	if err != nil {
//		startUpLog.Errorf("failed to load config: %v", err)
//
//		panic(err)
//	}
//
//	// 2. Initialize configured logger
//	startUpLog.Info("init logger")
//	opts, err := app.BuildAppLoggerOptions(conf)
//	if err != nil {
//		startUpLog.Errorf("failed to build app logger options: %v", err)
//
//		panic(err)
//	}
//	err = pkglog.Init(opts...)
//	if err != nil {
//		startUpLog.Errorf("failed to init logger: %v", err)
//
//		panic(err)
//	}
//	log := pkglog.GetLogger("main")
//	defer func() {
//		_ = pkglog.Close()
//	}()
//
//	// 3. Создание приложения
//	log.Info("create application")
//	appl, err := app.NewApplication(app.WithConfig(conf))
//	if err != nil {
//		log.Errorf("failed to create application: %v", err)
//
//		panic(errs.NewCommonError("failed to create application", err))
//	}
//
//	// 4. Инициализация приложения
//	log.Info("init application")
//	if err := appl.Init(); err != nil {
//		log.Errorf("failed to init application: %v", err)
//		_ = appl.Close()
//		panic(errs.NewCommonError("failed to init application", err))
//	}
//
//	// 5. Запуск приложения
//	log.Info("run application")
//	if err := appl.Run(); err != nil {
//		log.Errorf("failed to run application [%v]", err)
//	}
//
//	// 6. Освобождение ресурсов
//	log.Info("close application")
//	err = appl.Close()
//	if err != nil {
//		log.Errorf("failed to close application [%v]", err)
//	}
//
//	log.Info("shutdown application")
//}
