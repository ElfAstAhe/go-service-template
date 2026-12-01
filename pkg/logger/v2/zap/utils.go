package zap

import (
	"fmt"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func mapEnvToEncoderConfig(env Environment) (*zapcore.EncoderConfig, error) {
	prod := zap.NewProductionEncoderConfig()
	dev := zap.NewDevelopmentEncoderConfig()

	switch env {
	case EnvProduction:
		return &prod, nil
	case EnvDevelopment, EnvTest:
		return &dev, nil
	default:
		return nil, errs.NewCommonError(fmt.Sprintf("unknown environment [%s]", env), nil)
	}
}

func getTimeEncoder(name TimeEncoderName) (zapcore.TimeEncoder, error) {
	switch name {
	case TimeEncoderNameRFC3339:
		return zapcore.RFC3339TimeEncoder, nil
	case TimeEncoderNameRFC3339Nano:
		return zapcore.RFC3339NanoTimeEncoder, nil
	case TimeEncoderNameISO8601:
		return zapcore.RFC3339TimeEncoder, nil
	case TimeEncoderNameMillis:
		return zapcore.EpochMillisTimeEncoder, nil
	case TimeEncoderNameNanos:
		return zapcore.EpochNanosTimeEncoder, nil
	case TimeEncoderEpoch:
		return zapcore.EpochTimeEncoder, nil
	case TimeEncoderNameDefault:
		return zapcore.ISO8601TimeEncoder, nil
	default:
		return nil, errs.NewCommonError(fmt.Sprintf("unknown time encoder name [%s]", name), nil)
	}
}
