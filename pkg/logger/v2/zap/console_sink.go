package zap

import (
	"errors"
	"os"
	"syscall"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	v2 "github.com/ElfAstAhe/go-service-template/pkg/logger/v2"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// ConsoleSink реализует консольный приёмник логов на базе zapcore,
// направляющий форматированные записи в стандартный поток вывода (os.Stdout).
type ConsoleSink struct {
	opts *ConsoleOptions
	core zapcore.Core
}

var (
	_ v2.Sink      = (*ConsoleSink)(nil)
	_ coreProvider = (*ConsoleSink)(nil)
)

// NewConsoleSink создаёт новый неинициализированный экземпляр [ConsoleSink] с заданными параметрами.
// Для начала записи необходимо вызвать [ConsoleSink.Initialize].
// Возвращает ошибку, если opts равен nil.
func NewConsoleSink(opts *ConsoleOptions) (*ConsoleSink, error) {
	if utils.IsNil(opts) {
		return nil, errs.NewInvalidArgumentError("opts", "is required")
	}

	return &ConsoleSink{
		opts: opts,
	}, nil
}

// Initialize конфигурирует уровень логирования, кодировщик, цветовое оформление уровней
// и инициализирует внутреннее ядро zapcore.Core для записи в os.Stdout.
//
//goland:noinspection DuplicatedCode
func (cs *ConsoleSink) Initialize() error {
	// level
	lvl, err := zap.ParseAtomicLevel(cs.opts.Level.String())
	if err != nil {
		return errs.NewCommonError("log level parse failed", err)
	}
	// encoder config
	encConf, err := mapEnvToEncoderConfig(cs.opts.Env)
	if err != nil {
		return errs.NewCommonError("env to encoder conf sink init failed", err)
	}
	// time encoder
	timeEncoder, err := getTimeEncoder(cs.opts.TimeEncoder)
	if err != nil {
		return errs.NewCommonError("get time encoder failed", err)
	}
	encConf.EncodeTime = timeEncoder
	// color
	if cs.opts.Colored {
		encConf.EncodeLevel = zapcore.CapitalColorLevelEncoder
	}
	// encoder
	enc, err := getEncoder(cs.opts.Encoder, *encConf)
	if err != nil {
		return errs.NewCommonError("get encoder failed", err)
	}
	// write syncer
	ws := zapcore.AddSync(os.Stdout)
	// instance
	cs.core = zapcore.NewCore(enc, ws, lvl)

	return nil
}

// Core возвращает сконфигурированное ядро zapcore.Core для объединения в композитный логгер.
func (cs *ConsoleSink) Core() zapcore.Core {
	return cs.core
}

// Close сбрасывает буферы стандартного потока вывода.
// Безопасно для вызова на неинициализированном приёмнике и игнорирует ошибки синхронизации,
// характерные для небуферизованных терминалов и pipe в Unix-системах.
func (cs *ConsoleSink) Close() error {
	if utils.IsNil(cs.core) {
		return nil
	}

	if err := cs.core.Sync(); err != nil && !errors.Is(err, syscall.EINVAL) && !errors.Is(err, os.ErrInvalid) {
		return errs.NewCommonError("console sink close failed", err)
	}

	return nil
}
