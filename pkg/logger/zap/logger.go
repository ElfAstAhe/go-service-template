package zap

import (
	"errors"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/logger"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Logger реализует структурированный логгер на базе uber-go/zap
// с поддержкой нескольких приёмников (Tee) и управлением их жизненным циклом.
type Logger struct {
	opts      *logger.Options
	providers []coreProvider
	core      zapcore.Core
	logger    *zap.Logger
	sugar     *zap.SugaredLogger
}

var (
	_ logger.Logger = (*Logger)(nil)
	_ logger.Sink   = (*Logger)(nil)
)

// Builder создаёт и инициализирует экземпляр [v2.Logger] на базе zap
// с заданными общими параметрами и набором приёмников.
func Builder(options *logger.Options, sinks ...logger.Sink) (logger.Logger, error) {
	res, err := newLogger(options, sinks...)
	if err != nil {
		return nil, errs.NewCommonError("create logger failed", err)
	}
	if err := res.Initialize(); err != nil {
		_ = res.Close()

		return nil, errs.NewCommonError("init logger failed", err)
	}

	return res, nil
}

// newLogger валидирует аргументы и конструирует неинициализированный экземпляр [Logger].
// Перед использованием необходимо вызвать [Logger.Initialize].
func newLogger(options *logger.Options, sinks ...logger.Sink) (*Logger, error) {
	if utils.IsNil(options) {
		return nil, errs.NewInvalidArgumentError("options", "is required")
	}
	if len(sinks) == 0 {
		return nil, errs.NewInvalidArgumentError("sinks", "at least one sink is required")
	}

	providers := make([]coreProvider, 0, len(sinks))
	for _, sink := range sinks {
		if utils.IsNil(sink) {
			return nil, errs.NewInvalidArgumentError("sinks", "sink must not be nil")
		}
		cp, ok := sink.(coreProvider)
		if !ok {
			return nil, errs.NewInvalidArgumentError("sinks", "sink does not implement coreProvider interface")
		}
		providers = append(providers, cp)
	}

	return &Logger{
		opts:      options,
		providers: providers,
	}, nil
}

// Initialize собирает ядра всех приёмников, объединяет их через zapcore.NewTee
// и конструирует внутренний экземпляр *zap.Logger.
func (l *Logger) Initialize() error {
	cores := make([]zapcore.Core, 0, len(l.providers))

	// collect cores
	for _, provider := range l.providers {
		if !utils.IsNil(provider.Core()) {
			cores = append(cores, provider.Core())
		}
	}
	// check
	if len(cores) == 0 {
		return errs.NewCommonError("no initialized cores available", nil)
	}
	// apply stack trace level
	stacktraceLvl, err := zap.ParseAtomicLevel(l.opts.StacktraceLevel.String())
	if err != nil {
		return errs.NewCommonError("map stacktrace level failed", err)
	}
	// main tee core
	l.core = zapcore.NewTee(cores...)
	// res
	l.logger = zap.New(
		l.core,
		zap.WithCaller(l.opts.Caller),
		zap.AddCallerSkip(1),
		zap.AddStacktrace(stacktraceLvl),
	)
	// sugar
	l.sugar = l.logger.Sugar()

	return nil
}

// Close сбрасывает буферы и закрывает все привязанные приёмники логов.
func (l *Logger) Close() error {
	if err := closeProviders(l.providers...); err != nil {
		return errs.NewCommonError("logger close failed", err)
	}

	return nil
}

// ====================================================================
// Базовое неформатированное логирование (Basic Logging)
// ====================================================================

// Info записывает неформатированное информационное сообщение.
func (l *Logger) Info(args ...any) {
	l.sugar.Info(args...)
}

// Debug записывает неформатированное отладочное сообщение.
func (l *Logger) Debug(args ...any) {
	l.sugar.Debug(args...)
}

// Error записывает неформатированное сообщение об ошибке.
func (l *Logger) Error(args ...any) {
	l.sugar.Error(args...)
}

// Warn записывает неформатированное предупреждение.
func (l *Logger) Warn(args ...any) {
	l.sugar.Warn(args...)
}

// ====================================================================
// Форматированное логирование (Printf-Style Logging)
// ====================================================================

// Infof записывает информационное сообщение, отформатированное по шаблону fmt.Sprintf.
func (l *Logger) Infof(format string, args ...any) {
	l.sugar.Infof(format, args...)
}

// Debugf записывает отладочное сообщение, отформатированное по шаблону fmt.Sprintf.
func (l *Logger) Debugf(format string, args ...any) {
	l.sugar.Debugf(format, args...)
}

// Errorf записывает сообщение об ошибке, отформатированное по шаблону fmt.Sprintf.
func (l *Logger) Errorf(format string, args ...any) {
	l.sugar.Errorf(format, args...)
}

// Warnf записывает предупреждение, отформатированное по шаблону fmt.Sprintf.
func (l *Logger) Warnf(format string, args ...any) {
	l.sugar.Warnf(format, args...)
}

// ====================================================================
// Структурированное логирование (Structured Logging)
// ====================================================================

// InfoW фиксирует штатные высокоуровневые события рантайма с бизнес-контекстом в виде пар ключ-значение.
func (l *Logger) InfoW(msg string, keysAndValues ...any) {
	l.sugar.Infow(msg, keysAndValues...)
}

// WarnW логирует некритичные аномалии, временные сетевые сбои или работу ретраев брокеров.
func (l *Logger) WarnW(msg string, keysAndValues ...any) {
	l.sugar.Warnw(msg, keysAndValues...)
}

// ErrorW регистрирует критические системные сбои, отказы БД или фатальные нарушения инвариантов.
func (l *Logger) ErrorW(msg string, keysAndValues ...any) {
	l.sugar.Errorw(msg, keysAndValues...)
}

// DebugW выводит подробные технические трассировки сокетов и памяти для отладки на стейджинге.
func (l *Logger) DebugW(msg string, keysAndValues ...any) {
	l.sugar.Debugw(msg, keysAndValues...)
}

// ====================================================================
// Иерархия компонентов (Sub-Loggers)
// ====================================================================

// GetLogger порождает дочерний именованный экземпляр логгера (иерархия через точку: "parent.child"),
// автоматически прикрепляя маркер компонента name ко всем последующим записям.
func (l *Logger) GetLogger(name string) logger.Logger {
	child := l.logger.Named(name)

	return &Logger{
		opts:   l.opts,
		core:   l.core,
		logger: child,
		sugar:  child.Sugar(),
	}
}

// closeProviders закрывает все переданные приёмники, агрегируя возникшие ошибки.
func closeProviders(providers ...coreProvider) error {
	var errsList []error
	for _, provider := range providers {
		if utils.IsNil(provider) {
			continue
		}
		if err := provider.Close(); err != nil {
			errsList = append(errsList, err)
		}
	}
	err := errors.Join(errsList...)
	if err != nil {
		return errs.NewCommonError("providers close failed", err)
	}

	return nil
}
