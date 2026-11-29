package v2

import (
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
type Option func(*LoggerOptions)

// LoggerOptions инкапсулирует общую конфигурацию логгера и реестр настроенных выходных стоков.
type LoggerOptions struct {
	// Caller включает добавление метаданных о файле и строке вызова (caller) в каждую запись.
	Caller bool
	// StacktraceLevel задаёт минимальный порог важности для автоматической фиксации стектрейса.
	StacktraceLevel Level
	// SinkFactories содержит список абстрактных фабрик выходных стоков, объединяемых в Tee-конвейер.
	SinkFactories []SinkFactory
}

// NewLoggerOptions создаёт экземпляр LoggerOptions, инициализированный значениями по умолчанию.
func NewLoggerOptions() *LoggerOptions {
	return &LoggerOptions{
		Caller:          DefaultLoggerCaller,
		StacktraceLevel: DefaultLoggerStacktraceLevel,
		SinkFactories:   make([]SinkFactory, 0),
	}
}

// Validate проверяет корректность общих параметров логгера и поочерёдно валидирует
// все зарегистрированные выходные стоки до момента создания системных ресурсов.
func (lo *LoggerOptions) Validate() error {
	if _, err := ParseLevel(lo.StacktraceLevel.String()); err != nil {
		return errs.NewCommonError("stacktrace level parse failed", err)
	}
	if len(lo.SinkFactories) == 0 {
		return errs.NewCommonError("at least one logger sink factory is required", nil)
	}
	for _, sink := range lo.SinkFactories {
		if utils.IsNil(sink) {
			continue
		}
		if err := sink.Validate(); err != nil {
			return err
		}
	}

	return nil
}

// =====================================================
// Fluent API
// =====================================================

// WithCaller включает или отключает фиксацию места вызова (файл и строка) в записях лога.
func WithCaller(enabled bool) Option {
	return func(lo *LoggerOptions) {
		lo.Caller = enabled
	}
}

// WithStackTraceLevel задаёт минимальный уровень логирования, начиная с которого захватывается стектрейс.
func WithStackTraceLevel(level Level) Option {
	return func(lo *LoggerOptions) {
		lo.StacktraceLevel = level
	}
}

// WithFactory регистрирует сток в конфигурации логгера
func WithFactory(factory SinkFactory) Option {
	return func(lo *LoggerOptions) {
		lo.SinkFactories = append(lo.SinkFactories, factory)
	}
}
