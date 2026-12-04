package zap

import (
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/logger"
)

// Значения по умолчанию для конфигурации консольного стока логов.
const (
	// DefaultConsoleOptionEnv задаёт среду окружения
	DefaultConsoleOptionEnv Environment = EnvDevelopment
	// DefaultConsoleOptionLevel задаёт минимальный уровень логирования для консольного стока по умолчанию.
	DefaultConsoleOptionLevel logger.Level = logger.LevelInfo
	// DefaultConsoleOptionEncoder задаёт формат сериализации записей в консоль по умолчанию.
	DefaultConsoleOptionEncoder EncoderName = EncoderDefault
	// DefaultConsoleOptionTimeEncoder задаёт формат кодирования даты и времени
	DefaultConsoleOptionTimeEncoder TimeEncoderName = TimeEncoderNameISO8601
	// DefaultConsoleOptionColored определяет включение ANSI-цветов уровней при консольном формате вывода.
	DefaultConsoleOptionColored bool = true
)

// ConsoleOption представляет функциональную опцию (Functional Option) для настройки параметров ConsoleOptions.
type ConsoleOption func(*ConsoleOptions)

// ConsoleOptions инкапсулирует конфигурацию консольного стока логов (stdout/stderr).
type ConsoleOptions struct {
	// Level задаёт минимальный порог важности сообщений, записываемых в данный файл.
	Level logger.Level
	// Env среда окружения (dev, test, prod)
	Env Environment
	// Encoder определяет формат представления записей в файле (FormatConsole или FormatJSON).
	Encoder EncoderName
	// TimeEncoder метод кодировки времени и даты (по сути отображаемый формат)
	TimeEncoder TimeEncoderName
	// Colored включает цветовую подсветку уровней логирования (применяется только для FormatConsole).
	Colored bool
}

// NewConsoleOptions создаёт экземпляр ConsoleOptions, инициализированный значениями по умолчанию.
func NewConsoleOptions() *ConsoleOptions {
	return &ConsoleOptions{
		Env:         DefaultConsoleOptionEnv,
		Level:       DefaultConsoleOptionLevel,
		Encoder:     DefaultConsoleOptionEncoder,
		TimeEncoder: DefaultConsoleOptionTimeEncoder,
		Colored:     DefaultConsoleOptionColored,
	}
}

// Validate проверяет корректность и семантическую непротиворечивость параметров консольного стока.
//
//goland:noinspection DuplicatedCode
func (co *ConsoleOptions) Validate() error {
	if err := co.Level.Validate(); err != nil {
		return errs.NewCommonError("log level validation failed", err)
	}
	if err := co.Env.Validate(); err != nil {
		return errs.NewCommonError("env validation failed", err)
	}
	if err := co.Encoder.Validate(); err != nil {
		return errs.NewCommonError("encoder validation failed", err)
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
func WithConsoleLevel(level logger.Level) ConsoleOption {
	return func(co *ConsoleOptions) {
		co.Level = level
	}
}

// WithConsoleEncoder устанавливает формат сериализации записей (json или console) для консольного стока.
func WithConsoleEncoder(name EncoderName) ConsoleOption {
	return func(co *ConsoleOptions) {
		co.Encoder = name
	}
}

// WithConsoleColored включает или отключает цветовую подсветку уровней при консольном формате вывода.
func WithConsoleColored(colored bool) ConsoleOption {
	return func(co *ConsoleOptions) {
		co.Colored = colored
	}
}
