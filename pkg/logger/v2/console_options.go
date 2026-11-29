package v2

import (
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// Значения по умолчанию для конфигурации консольного стока логов.
const (
	// DefaultConsoleOptionLevel задаёт минимальный уровень логирования для консольного стока по умолчанию.
	DefaultConsoleOptionLevel Level = LevelInfo
	// DefaultConsoleOptionFormat задаёт формат сериализации записей в консоль по умолчанию.
	DefaultConsoleOptionFormat Format = FormatConsole
	// DefaultConsoleOptionColored определяет включение ANSI-цветов уровней при консольном формате вывода.
	DefaultConsoleOptionColored bool = true
)

// ConsoleOption представляет функциональную опцию (Functional Option) для настройки параметров ConsoleOptions.
type ConsoleOption func(*ConsoleOptions)

// ConsoleOptions инкапсулирует конфигурацию консольного стока логов (stdout/stderr).
type ConsoleOptions struct {
	// Level задаёт минимальный порог важности сообщений, выводимых в консоль.
	Level Level
	// Format определяет формат представления записей в консоли (FormatConsole или FormatJSON).
	Format Format
	// Colored включает цветовую подсветку уровней логирования (применяется только для FormatConsole).
	Colored bool
	//
	// factoryBuilder
	factoryBuilder SinkFactoryBuilderFunc
}

// NewConsoleOptions создаёт экземпляр ConsoleOptions, инициализированный значениями по умолчанию.
func NewConsoleOptions() *ConsoleOptions {
	return &ConsoleOptions{
		Level:   DefaultConsoleOptionLevel,
		Format:  DefaultConsoleOptionFormat,
		Colored: DefaultConsoleOptionColored,
	}
}

// Validate проверяет корректность и семантическую непротиворечивость параметров консольного стока.
func (co *ConsoleOptions) Validate() error {
	if utils.IsNil(co.factoryBuilder) {
		return errs.NewCommonError("factory builder is required", nil)
	}
	if _, err := ParseLevel(co.Level.String()); err != nil {
		return errs.NewCommonError("log level parse failed", err)
	}
	if _, err := ParseFormat(co.Format.String()); err != nil {
		return errs.NewCommonError("format parse failed", err)
	}

	return nil
}

// =====================================================
// Fluent API
// =====================================================

// WithConsoleLevel устанавливает минимальный уровень логирования для консольного стока.
func WithConsoleLevel(level Level) ConsoleOption {
	return func(co *ConsoleOptions) {
		co.Level = level
	}
}

// WithConsoleFormat устанавливает формат сериализации записей (json или console) для консольного стока.
func WithConsoleFormat(format Format) ConsoleOption {
	return func(co *ConsoleOptions) {
		co.Format = format
	}
}

// WithConsoleColored включает или отключает цветовую подсветку уровней при консольном формате вывода.
func WithConsoleColored(colored bool) ConsoleOption {
	return func(co *ConsoleOptions) {
		co.Colored = colored
	}
}

// WithConsoleFactoryBuilder определяет factory builder
func WithConsoleFactoryBuilder(factoryBuilder SinkFactoryBuilderFunc) ConsoleOption {
	return func(co *ConsoleOptions) {
		co.factoryBuilder = factoryBuilder
	}
}
