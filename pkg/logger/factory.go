package logger

import (
	"errors"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// loggerFactory собирает [Options], валидирует их, создаёт и инициализирует все [Sink],
// а затем конструирует [Logger] с помощью зарегистрированного билдера.
func loggerFactory(options ...Option) (Logger, error) {
	opts := NewOptions()
	for _, option := range options {
		if !utils.IsNil(option) {
			option(opts)
		}
	}
	if err := opts.Validate(); err != nil {
		return nil, errs.NewCommonError("logger options validation failed", err)
	}

	sinks := make([]Sink, 0, len(opts.SinkFactories))
	for _, f := range opts.SinkFactories {
		if utils.IsNil(f) {
			_ = closeSinks(sinks...)

			return nil, errs.NewCommonError("sink factory is required", nil)
		}
		if err := f.Validate(); err != nil {
			_ = closeSinks(sinks...)

			return nil, errs.NewCommonError("sink factory validation failed", err)
		}
		sink, err := f.Build()
		if err != nil {
			_ = closeSinks(sinks...)

			return nil, errs.NewCommonError("sink build failed", err)
		}
		if utils.IsNil(sink) {
			_ = closeSinks(sinks...)

			return nil, errs.NewCommonError("built sink must not be nil", nil)
		}
		sinks = append(sinks, sink)

		if err := sink.Initialize(); err != nil {
			_ = closeSinks(sinks...)

			return nil, errs.NewCommonError("sink initialize failed", err)
		}
	}

	lg, err := opts.Builder(opts, sinks...)
	if err != nil {
		_ = closeSinks(sinks...)

		return nil, errs.NewCommonError("logger build failed", err)
	}

	return lg, nil
}

// closeSinks закрывает все переданные стоки, агрегируя возникшие ошибки.
func closeSinks(sinks ...Sink) error {
	var errsList []error
	for _, s := range sinks {
		if utils.IsNil(s) {
			continue
		}
		if err := s.Close(); err != nil {
			errsList = append(errsList, err)
		}
	}
	if err := errors.Join(errsList...); err != nil {
		return errs.NewCommonError("sinks close failed", err)
	}

	return nil
}
