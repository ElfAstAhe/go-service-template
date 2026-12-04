package main

import (
	"github.com/ElfAstAhe/go-service-template/internal/app"
	"github.com/ElfAstAhe/go-service-template/internal/config"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/logger"
	v2 "github.com/ElfAstAhe/go-service-template/pkg/logger/v2"
	"github.com/ElfAstAhe/go-service-template/pkg/logger/v2/zap"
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
	// 0. Init startup logger
	err := v2.Init(zap.BuildStartUpOptions()...)
	if err != nil {
		panic(err)
	}
	startUpLog := v2.GetLogger("main")

	// 1. Load configuration
	startUpLog.Info("init config")
	conf, err := config.Load()
	if err != nil {
		startUpLog.Errorf("failed to load config: %v", err)

		panic(err)
	}

	// 2. Initialize configured logger
	startUpLog.Info("init logger")
	opts, err := app.BuildAppLoggerOptions(conf)
	if err != nil {
		startUpLog.Errorf("failed to build app logger options: %v", err)

		panic(err)
	}
	err = v2.Init(opts...)
	if err != nil {
		startUpLog.Errorf("failed to init logger: %v", err)

		panic(err)
	}
	log := v2.GetLogger("main")
	oldLog, ok := log.(logger.Logger)

	defer func() {
		_ = v2.Close()
	}()

	// 3. Создание приложения
	startUpLog.Info("create application")
	appl, err := app.NewApplication(app.WithConfig(conf), app.WithLogger(oldLog))
	if err != nil {
		startUpLog.Errorf("failed to create application: %v", err)

		panic(errs.NewCommonError("failed to create application", err))
	}

	// 4. Инициализация приложения
	startUpLog.Info("init application")
	if err := appl.Init(); err != nil {
		startUpLog.Errorf("failed to init application: %v", err)
		_ = appl.Close()
		panic(errs.NewCommonError("failed to init application", err))
	}

	// 5. Запуск приложения
	startUpLog.Info("run application")
	if err := appl.Run(); err != nil {
		startUpLog.Errorf("failed to run application [%v]", err)
	}

	// 6. Освобождение ресурсов
	startUpLog.Info("close application")
	err = appl.Close()
	if err != nil {
		startUpLog.Errorf("failed to close application [%v]", err)
	}

	startUpLog.Info("shutdown application")
}
