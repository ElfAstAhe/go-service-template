package zap

import (
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	v2 "github.com/ElfAstAhe/go-service-template/pkg/logger/v2"
)

// Значения по умолчанию для конфигурации консольного стока логов.
const (
	// DefaultConsoleOptionEnv задаёт среду окружения
	DefaultConsoleOptionEnv Environment = EnvDevelopment
	// DefaultConsoleOptionLevel задаёт минимальный уровень логирования для консольного стока по умолчанию.
	DefaultConsoleOptionLevel v2.Level = v2.LevelInfo
	// DefaultConsoleOptionFormat задаёт формат сериализации записей в консоль по умолчанию.
	DefaultConsoleOptionFormat v2.Format = v2.FormatConsole
	// DefaultConsoleOptionColored определяет включение ANSI-цветов уровней при консольном формате вывода.
	DefaultConsoleOptionColored bool = true
)

// ConsoleOption представляет функциональную опцию (Functional Option) для настройки параметров ConsoleOptions.
type ConsoleOption func(*ConsoleOptions)

// ConsoleOptions инкапсулирует конфигурацию консольного стока логов (stdout/stderr).
type ConsoleOptions struct {
	// Level задаёт минимальный порог важности сообщений, выводимых в консоль.
	Level v2.Level
	// Format определяет формат представления записей в консоли (FormatConsole или FormatJSON).
	Format v2.Format
	// Env среда окружения (dev, prod, test)
	Env Environment
	// TimeEncoder метод кодировки времени и даты (по сути отображаемый формат)
	TimeEncoder TimeEncoderName
	// Colored включает цветовую подсветку уровней логирования (применяется только для FormatConsole).
	Colored bool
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
	if err := co.Level.Validate(); err != nil {
		return errs.NewCommonError("log level validation failed", err)
	}
	if err := co.Format.Validate(); err != nil {
		return errs.NewCommonError("format validation failed", err)
	}
	if err := co.Env.Validate(); err != nil {
		return errs.NewCommonError("env validation failed", err)
	}
	if err := co.TimeEncoder.Validate(); err != nil {
		return errs.NewCommonError("time encoder validation failed", err)
	}

	return nil
}

// =====================================================
// Fluent API
// =====================================================

// WithConsoleEnv устанавливает среду окружения
func WithConsoleEnv(env Environment) ConsoleOption {
	return func(co *ConsoleOptions) {
		co.Env = env
	}
}

// WithConsoleTimeEncoder устанавливает кодировку даты и времени (по сути отображаемый формат даты)
func WithConsoleTimeEncoder(timeEncoder TimeEncoderName) ConsoleOption {
	return func(co *ConsoleOptions) {
		co.TimeEncoder = timeEncoder
	}
}

// WithConsoleLevel устанавливает минимальный уровень логирования для консольного стока.
func WithConsoleLevel(level v2.Level) ConsoleOption {
	return func(co *ConsoleOptions) {
		co.Level = level
	}
}

// WithConsoleFormat устанавливает формат сериализации записей (json или console) для консольного стока.
func WithConsoleFormat(format v2.Format) ConsoleOption {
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
