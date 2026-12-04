package logger

import (
	"errors"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// Значения по умолчанию для корневой конфигурации подсистемы логирования.
const (
	// DefaultLoggerCaller определяет включение записи файла и номера строки места вызова лога.
	DefaultLoggerCaller bool = true
	// DefaultLoggerStacktraceLevel задаёт минимальный уровень важности сообщений для автоматического захвата стектрейса.
	DefaultLoggerStacktraceLevel Level = LevelError
)

// Option представляет функциональную опцию (Functional Option) для настройки корневых параметров LoggerOptions.
type Option func(*Options)

// Options инкапсулирует общую конфигурацию логгера и реестр настроенных выходных стоков.
type Options struct {
	// Caller включает добавление метаданных о файле и строке вызова (caller) в каждую запись.
	Caller bool
	// StacktraceLevel задаёт минимальный порог важности для автоматической фиксации стектрейса.
	StacktraceLevel Level
	// SinkFactories содержит список абстрактных фабрик выходных стоков, объединяемых в Tee-конвейер.
	SinkFactories []SinkFactory
	// Builder задаёт билдер логгера
	Builder func(*Options, ...Sink) (Logger, error)
}

// NewOptions создаёт экземпляр LoggerOptions, инициализированный значениями по умолчанию.
func NewOptions() *Options {
	return &Options{
		Caller:          DefaultLoggerCaller,
		StacktraceLevel: DefaultLoggerStacktraceLevel,
		SinkFactories:   make([]SinkFactory, 0),
	}
}

// Validate проверяет корректность общих параметров логгера и поочерёдно валидирует
// все зарегистрированные выходные стоки до момента создания системных ресурсов.
func (lo *Options) Validate() error {
	if _, err := ParseLevel(lo.StacktraceLevel.String()); err != nil {
		return errs.NewCommonError("stacktrace level parse failed", err)
	}
	if len(lo.SinkFactories) == 0 {
		return errs.NewCommonError("at least one logger sink factory is required", nil)
	}
	var validateErrs []error
	for _, sinkFactory := range lo.SinkFactories {
		if utils.IsNil(sinkFactory) {
			continue
		}
		err := sinkFactory.Validate()
		if err != nil {
			validateErrs = append(validateErrs, err)
		}
	}
	err := errors.Join(validateErrs...)
	if err != nil {
		return errs.NewCommonError("sink factory validation failed", err)
	}
	if utils.IsNil(lo.Builder) {
		return errs.NewCommonError("builder is required", nil)
	}

	return nil
}

// =====================================================
// Fluent API
// =====================================================

// WithCaller включает или отключает фиксацию места вызова (файл и строка) в записях лога.
func WithCaller(enabled bool) Option {
	return func(lo *Options) {
		lo.Caller = enabled
	}
}

// WithStackTraceLevel задаёт минимальный уровень логирования, начиная с которого захватывается стектрейс.
func WithStackTraceLevel(level Level) Option {
	return func(lo *Options) {
		lo.StacktraceLevel = level
	}
}

// WithSinkFactory регистрирует сток в конфигурации логгера
func WithSinkFactory(factory SinkFactory) Option {
	return func(lo *Options) {
		if !utils.IsNil(factory) {
			lo.SinkFactories = append(lo.SinkFactories, factory)
		}
	}
}

// WithBuilder регистрирует фабрику логгера
func WithBuilder(builder func(*Options, ...Sink) (Logger, error)) Option {
	return func(lo *Options) {
		if !utils.IsNil(builder) {
			lo.Builder = builder
		}
	}
}
