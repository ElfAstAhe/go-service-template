package zap

import (
	v2 "github.com/ElfAstAhe/go-service-template/pkg/logger/v2"
)

type ConsoleFactory struct {
	opts *v2.ConsoleOptions
}

var _ v2.SinkFactory = (*ConsoleFactory)(nil)

func NewConsoleFactory(opts *v2.ConsoleOptions) *ConsoleFactory {
	return &ConsoleFactory{
		opts: opts,
	}
}

func (cf *ConsoleFactory) Validate() error {
	//TODO implement me
	panic("implement me")
}

func (cf *ConsoleFactory) Build() (v2.Sink, error) {
	//TODO implement me
	panic("implement me")
}

func ConsoleFactoryBuilder(options ...v2.ConsoleOption) *ConsoleFactory {
	opts := v2.NewConsoleOptions()
	for _, option := range options {
		option(opts)
	}

	return NewConsoleFactory(opts)
}
