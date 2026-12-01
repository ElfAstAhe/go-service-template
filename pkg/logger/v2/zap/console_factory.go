package zap

import (
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	v2 "github.com/ElfAstAhe/go-service-template/pkg/logger/v2"
)

type ConsoleFactory struct {
	opts *ConsoleOptions
}

var _ v2.SinkFactory = (*ConsoleFactory)(nil)

func (cf *ConsoleFactory) Validate() error {
	if err := cf.opts.Validate(); err != nil {
		return errs.NewCommonError("options validation failed", err)
	}

	return nil
}

func (cf *ConsoleFactory) Build() (v2.Sink, error) {
	inst, err := NewConsole(cf.opts)
	if err != nil {
		return nil, errs.NewCommonError("build console sink failed", err)
	}

	return inst, nil
}

func ConsoleFactoryBuilder(options ...ConsoleOption) *ConsoleFactory {
	opts := NewConsoleOptions()
	for _, option := range options {
		option(opts)
	}

	return &ConsoleFactory{opts: opts}
}
