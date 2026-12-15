package app

import (
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	pkglog "github.com/ElfAstAhe/go-service-template/pkg/logger"
	pkglogzap "github.com/ElfAstAhe/go-service-template/pkg/logger/zap"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// ConfigLoaderFunc загружает и валидирует конфигурацию конкретного микросервиса.
type ConfigLoaderFunc[C any] func() (C, error)

// LoggerOptionsBuilderFunc формирует набор опций логгера [pkglog.Option] на основе загруженной конфигурации.
type LoggerOptionsBuilderFunc[C any] func(cfg C) ([]pkglog.Option, error)

// FactoryFunc создает экземпляр [Application] на основе загруженной конфигурации.
type FactoryFunc[C any] func(cfg C) (Application, error)

// Bootstrap инкапсулирует единый стандартный жизненный цикл запуска и остановки микросервиса:
//  1. Инициализация базового startup-логгера.
//  2. Загрузка и валидация конфигурации через loadConfig.
//  3. Переключение на основной конфигурируемый логгер через buildLoggerOpts.
//  4. Сборка экземпляра [Application] через createApp.
//  5. Последовательное выполнение фаз жизненного цикла: [Application.Init] -> [Application.Run] -> [Application.Stop] -> [Application.Close].
//
// Предназначена для вызова из функции main() с последующим os.Exit(1) при ненулевой ошибке.
func Bootstrap[C any](
	loadConfig ConfigLoaderFunc[C],
	buildLoggerOpts LoggerOptionsBuilderFunc[C],
	createApp FactoryFunc[C],
) error {
	log := pkglog.GetLogger("bootstrap")

	log.Info("check income params")
	if utils.IsNil(loadConfig) {
		return errs.NewInvalidArgumentError("loadConfig", "is required")
	}
	if utils.IsNil(buildLoggerOpts) {
		return errs.NewInvalidArgumentError("buildLoggerOpts", "is required")
	}
	if utils.IsNil(createApp) {
		return errs.NewInvalidArgumentError("createApp", "is required")
	}

	log.Info("init startup logger")
	// 0. Init startup logger
	if err := pkglog.Init(pkglogzap.BuildStartUpOptions()...); err != nil {
		log.Errorf("failed to init startup logger: %v", err)
		return errs.NewCommonError("init startup logger failed", err)
	}
	defer func() {
		_ = pkglog.Close()
	}()

	log = pkglog.GetLogger("bootstrap")

	// 1. Load configuration
	log.Info("init config")
	conf, err := loadConfig()
	if err != nil {
		log.Errorf("failed to load config: %v", err)
		return err
	}

	// 2. Initialize configured logger
	log.Info("init logger")
	opts, err := buildLoggerOpts(conf)
	if err != nil {
		log.Errorf("failed to build app logger options: %v", err)
		return err
	}
	if err := pkglog.Init(opts...); err != nil {
		log.Errorf("failed to init logger: %v", err)
		return errs.NewCommonError("init app logger failed", err)
	}
	log = pkglog.GetLogger("bootstrap")

	// 3. Create application
	log.Info("create application")
	app, err := createApp(conf)
	if err != nil {
		log.Errorf("failed to create application: %v", err)
		return errs.NewCommonError("failed to create application", err)
	}
	if utils.IsNil(app) {
		log.Error("create application returned nil instance")
		return errs.NewCommonError("create application returned nil instance", nil)
	}
	defer func() {
		log.Info("close application")
		if closeErr := app.Close(); closeErr != nil {
			log.Errorf("failed to close application [%v]", closeErr)
		}
	}()

	// 4. Init application (Bootstrap Phase)
	log.Info("init application")
	if err := app.Init(); err != nil {
		log.Errorf("failed to init application: %v", err)
		return errs.NewCommonError("failed to init application", err)
	}

	// 5. Run application (Execution Phase)
	log.Info("run application")
	runErr := app.Run()
	if runErr != nil {
		log.Errorf("failed to run application [%v]", runErr)
	}

	// 6. Stop application (Graceful Shutdown Phase)
	log.Info("stop application")
	if stopErr := app.Stop(); stopErr != nil {
		log.Errorf("failed to stop application [%v]", stopErr)
		if runErr == nil {
			return errs.NewCommonError("failed to stop application", stopErr)
		}
	}

	if runErr != nil {
		return runErr
	}

	log.Info("shutdown application")

	return nil
}
