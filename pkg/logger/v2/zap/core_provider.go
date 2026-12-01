package zap

import (
	"go.uber.org/zap/zapcore"
)

type coreProvider interface {
	Core() zapcore.Core
	Close() error
}
