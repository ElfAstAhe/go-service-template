package zap

import (
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	v2 "github.com/ElfAstAhe/go-service-template/pkg/logger/v2"
	"go.uber.org/zap/zapcore"
)

type Console struct {
	opts *ConsoleOptions
	core zapcore.Core
}

var _ v2.Sink = (*Console)(nil)

func NewConsole(opts *ConsoleOptions) (*Console, error) {
	// validation
	if err := opts.Validate(); err != nil {
		return nil, errs.NewCommonError("options validation failed", err)
	}
	res := &Console{
		opts: opts,
	}

	return res, nil
}

func (c *Console) Initialize() error {
	// ToDo: implement

	return nil
}

func (c *Console) Close() error {
	return nil
}
