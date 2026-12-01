package zap

import (
	v2 "github.com/ElfAstAhe/go-service-template/pkg/logger/v2"
)

type Logger struct {
}

var _ v2.Sink = (*Logger)(nil)

func (l *Logger) Initialize() error {
	// ToDo: implement

	return nil
}

func (l *Logger) Close() error {
	// ToDo: implement

	return nil
}

func LoggerFactory(opts v2.Options) (v2.Logger, error) {
	// ToDo: implement

	return nil, nil
}
