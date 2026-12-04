package zap

import (
	"fmt"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/logger"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// BuildStartUpOptions формирует набор опций [v2.Option] для раннего стартового логгера
// (вывод в консоль на уровне Info до загрузки основной конфигурации приложения).
func BuildStartUpOptions() []logger.Option {
	return []logger.Option{
		logger.WithBuilder(Builder),
		logger.WithCaller(true),
		logger.WithStackTraceLevel(logger.LevelError),
		logger.WithSinkFactory(ConsoleFactoryBuilder(
			WithConsoleLevel(logger.LevelInfo),
			WithConsoleEncoder(EncoderDefault),
			WithConsoleTimeEncoder(TimeEncoderNameDefault),
			WithConsoleEnv(EnvDevelopment),
			WithConsoleColored(true),
		)),
	}
}

// mapEnvToEncoderConfig возвращает базовую конфигурацию кодировщика zapcore
// в соответствии с заданным окружением выполнения [Environment].
func mapEnvToEncoderConfig(env Environment) (*zapcore.EncoderConfig, error) {
	switch env {
	case EnvProduction:
		cfg := zap.NewProductionEncoderConfig()
		return &cfg, nil
	case EnvDevelopment, EnvTest:
		cfg := zap.NewDevelopmentEncoderConfig()
		return &cfg, nil
	default:
		return nil, errs.NewCommonError(fmt.Sprintf("unknown environment [%s]", env), nil)
	}
}

// getTimeEncoder сопоставляет символьное имя [TimeEncoderName]
// с соответствующей функцией сериализации времени zapcore.TimeEncoder.
func getTimeEncoder(name TimeEncoderName) (zapcore.TimeEncoder, error) {
	switch name {
	case TimeEncoderNameRFC3339:
		return zapcore.RFC3339TimeEncoder, nil
	case TimeEncoderNameRFC3339Nano:
		return zapcore.RFC3339NanoTimeEncoder, nil
	case TimeEncoderNameISO8601, TimeEncoderNameDefault:
		return zapcore.ISO8601TimeEncoder, nil
	case TimeEncoderNameMillis:
		return zapcore.EpochMillisTimeEncoder, nil
	case TimeEncoderNameNanos:
		return zapcore.EpochNanosTimeEncoder, nil
	case TimeEncoderNameEpoch:
		return zapcore.EpochTimeEncoder, nil
	default:
		return nil, errs.NewCommonError(fmt.Sprintf("unknown time encoder name [%s]", name), nil)
	}
}

// getEncoder создаёт экземпляр zapcore.Encoder на основе имени [EncoderName]
// и переданной конфигурации кодировщика.
func getEncoder(name EncoderName, conf zapcore.EncoderConfig) (zapcore.Encoder, error) {
	switch name {
	case EncoderConsole, EncoderDefault:
		return zapcore.NewConsoleEncoder(conf), nil
	case EncoderJSON:
		return zapcore.NewJSONEncoder(conf), nil
	default:
		return nil, errs.NewCommonError(fmt.Sprintf("unknown encoder [%s]", name), nil)
	}
}
