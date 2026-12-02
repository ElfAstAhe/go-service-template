package zap

import (
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	v2 "github.com/ElfAstAhe/go-service-template/pkg/logger/v2"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// ConsoleFactory конфигурирует и создаёт экземпляры консольного приёмника логов [ConsoleSink].
type ConsoleFactory struct {
	opts *ConsoleOptions
}

var _ v2.SinkFactory = (*ConsoleFactory)(nil)

// ConsoleFactoryBuilder создаёт экземпляр [ConsoleFactory], применяя переданные функциональные опции [ConsoleOption]
// поверх конфигурации по умолчанию.
func ConsoleFactoryBuilder(options ...ConsoleOption) *ConsoleFactory {
	opts := NewConsoleOptions()
	for _, option := range options {
		if option != nil {
			option(opts)
		}
	}

	return &ConsoleFactory{opts: opts}
}

// Validate проверяет корректность параметров конфигурации консольного приёмника.
func (cf *ConsoleFactory) Validate() error {
	if utils.IsNil(cf.opts) {
		return errs.NewInvalidArgumentError("opts", "is required")
	}
	if err := cf.opts.Validate(); err != nil {
		return errs.NewCommonError("options validation failed", err)
	}

	return nil
}

// Build валидирует конфигурацию и создаёт новый неинициализированный экземпляр [ConsoleSink].
func (cf *ConsoleFactory) Build() (v2.Sink, error) {
	if err := cf.Validate(); err != nil {
		return nil, errs.NewCommonError("build console sink failed", err)
	}

	inst, err := NewConsoleSink(cf.opts)
	if err != nil {
		return nil, errs.NewCommonError("build console sink failed", err)
	}

	return inst, nil
}
