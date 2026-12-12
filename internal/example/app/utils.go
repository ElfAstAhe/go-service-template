package app

import (
	"github.com/ElfAstAhe/go-service-template/internal/example/config"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	pkglog "github.com/ElfAstAhe/go-service-template/pkg/logger"
	pkglogzap "github.com/ElfAstAhe/go-service-template/pkg/logger/zap"
)

// BuildAppLoggerOptions формирует набор функциональных опций [pkglog.Option] для инициализации
// глобального логгера приложения на основе загруженной конфигурации [config.Config].
func BuildAppLoggerOptions(conf *config.Config) ([]pkglog.Option, error) {
	logEnv, err := pkglogzap.ParseEnvironment(conf.App.Env)
	if err != nil {
		return nil, errs.NewCommonError("failed to parse log environment variables", err)
	}

	options := []pkglog.Option{
		pkglog.WithCaller(conf.Log.Caller),
		pkglog.WithStackTraceLevel(pkglog.Level(conf.Log.StackTraceLevel)),
		pkglog.WithBuilder(pkglogzap.Builder),
	}
	if conf.Log.Console.Enabled {
		options = append(options,
			pkglog.WithSinkFactory(
				pkglogzap.ConsoleFactoryBuilder(
					pkglogzap.WithConsoleEnv(logEnv),
					pkglogzap.WithConsoleLevel(pkglog.Level(conf.Log.Console.Level)),
					pkglogzap.WithConsoleEncoder(pkglogzap.EncoderName(conf.Log.Console.Encoder)),
					pkglogzap.WithConsoleTimeEncoder(pkglogzap.TimeEncoderName(conf.Log.Console.TimeEncoder)),
					pkglogzap.WithConsoleColored(conf.Log.Console.Colored))))
	}
	if conf.Log.File.Enabled {
		options = append(options,
			pkglog.WithSinkFactory(
				pkglogzap.FileFactoryBuilder(
					pkglogzap.WithFileEnv(logEnv),
					pkglogzap.WithFileLevel(pkglog.Level(conf.Log.File.Level)),
					pkglogzap.WithFileEncoder(pkglogzap.EncoderName(conf.Log.File.Encoder)),
					pkglogzap.WithFileTimeEncoder(pkglogzap.TimeEncoderName(conf.Log.File.TimeEncoder)),
					pkglogzap.WithFilePath(conf.Log.File.FilePath),
					pkglogzap.WithFileMaxSizeMb(conf.Log.File.MaxSizeMb),
					pkglogzap.WithFileMaxAgeDays(conf.Log.File.MaxAgeDays),
					pkglogzap.WithFileMaxBackups(conf.Log.File.MaxBackups),
					pkglogzap.WithFileBackupNameLocalTime(conf.Log.File.BackupsLocalTime),
					pkglogzap.WithFileCompress(conf.Log.File.Compress))))
	}

	return options, nil
}
