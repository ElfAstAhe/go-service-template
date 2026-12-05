package logger

import (
	"fmt"
	"os"
	"strings"
)

type fallbackLevel int

const (
	fallbackLevelDebug fallbackLevel = iota
	fallbackLevelInfo
	fallbackLevelWarn
	fallbackLevelError
)

func parseFallbackLevel(level string) fallbackLevel {
	switch strings.ToUpper(strings.TrimSpace(level)) {
	case "DEBUG":
		return fallbackLevelDebug
	case "WARN", "WARNING":
		return fallbackLevelWarn
	case "ERROR":
		return fallbackLevelError
	default:
		return fallbackLevelInfo
	}
}

// fallbackLogger обеспечивает потокобезопасную не-nil реализацию [Logger]
// до вызова [Init] и после вызова [Close], выводя сообщения в [os.Stderr]
// с учётом минимального уровня логирования.
//
// Предотвращает паники при обращении к логгеру на ранних этапах запуска сервиса,
// при завершении работы приложения и в юнит-тестах без инициализации.
type fallbackLogger struct {
	name  string
	level fallbackLevel
}

// newFallbackLogger создает корневой экземпляр резервного логгера с уровнем INFO по умолчанию.
func newFallbackLogger() Logger {
	return newFallbackLoggerWithLevel("error")
}

// newFallbackLoggerWithLevel создает корневой экземпляр резервного логгера с заданным уровнем логирования.
// Поддерживаемые значения: "DEBUG", "INFO", "WARN", "ERROR" (регистр не важен; по умолчанию — "INFO").
func newFallbackLoggerWithLevel(level string) Logger {
	return &fallbackLogger{level: parseFallbackLevel(level)}
}

// Info записывает информационное сообщение в [os.Stderr], если активен уровень INFO или ниже.
func (l *fallbackLogger) Info(args ...any) {
	if l.enabled(fallbackLevelInfo) {
		l.print("INFO", fmt.Sprint(args...))
	}
}

// Debug записывает отладочное сообщение в [os.Stderr], если активен уровень DEBUG.
func (l *fallbackLogger) Debug(args ...any) {
	if l.enabled(fallbackLevelDebug) {
		l.print("DEBUG", fmt.Sprint(args...))
	}
}

// Error записывает сообщение об ошибке в [os.Stderr], если активен уровень ERROR или ниже.
func (l *fallbackLogger) Error(args ...any) {
	if l.enabled(fallbackLevelError) {
		l.print("ERROR", fmt.Sprint(args...))
	}
}

// Warn записывает предупреждение в [os.Stderr], если активен уровень WARN или ниже.
func (l *fallbackLogger) Warn(args ...any) {
	if l.enabled(fallbackLevelWarn) {
		l.print("WARN", fmt.Sprint(args...))
	}
}

// Infof записывает форматированное информационное сообщение в [os.Stderr], если активен уровень INFO или ниже.
func (l *fallbackLogger) Infof(format string, args ...any) {
	if l.enabled(fallbackLevelInfo) {
		l.print("INFO", fmt.Sprintf(format, args...))
	}
}

// Debugf записывает форматированное отладочное сообщение в [os.Stderr], если активен уровень DEBUG.
func (l *fallbackLogger) Debugf(format string, args ...any) {
	if l.enabled(fallbackLevelDebug) {
		l.print("DEBUG", fmt.Sprintf(format, args...))
	}
}

// Errorf записывает форматированное сообщение об ошибке в [os.Stderr], если активен уровень ERROR или ниже.
func (l *fallbackLogger) Errorf(format string, args ...any) {
	if l.enabled(fallbackLevelError) {
		l.print("ERROR", fmt.Sprintf(format, args...))
	}
}

// Warnf записывает форматированное предупреждение в [os.Stderr], если активен уровень WARN или ниже.
func (l *fallbackLogger) Warnf(format string, args ...any) {
	if l.enabled(fallbackLevelWarn) {
		l.print("WARN", fmt.Sprintf(format, args...))
	}
}

// InfoW записывает структурированное информационное сообщение с парами ключ-значение в [os.Stderr].
func (l *fallbackLogger) InfoW(msg string, kv ...any) {
	if l.enabled(fallbackLevelInfo) {
		l.printW("INFO", msg, kv...)
	}
}

// WarnW записывает структурированное предупреждение с парами ключ-значение в [os.Stderr].
func (l *fallbackLogger) WarnW(msg string, kv ...any) {
	if l.enabled(fallbackLevelWarn) {
		l.printW("WARN", msg, kv...)
	}
}

// ErrorW записывает структурированное сообщение об ошибке с парами ключ-значение в [os.Stderr].
func (l *fallbackLogger) ErrorW(msg string, kv ...any) {
	if l.enabled(fallbackLevelError) {
		l.printW("ERROR", msg, kv...)
	}
}

// DebugW записывает структурированное отладочное сообщение с парами ключ-значение в [os.Stderr].
func (l *fallbackLogger) DebugW(msg string, kv ...any) {
	if l.enabled(fallbackLevelDebug) {
		l.printW("DEBUG", msg, kv...)
	}
}

// GetLogger возвращает дочерний именованный экземпляр [fallbackLogger] с наследованием текущего уровня логирования.
//
// Если name пуст, возвращается текущий экземпляр. Если у родительского логгера
// уже задано имя, новое имя добавляется через точку (например, "parent.child").
func (l *fallbackLogger) GetLogger(name string) Logger {
	if name == "" {
		return l
	}
	if l.name == "" {
		return &fallbackLogger{name: name, level: l.level}
	}

	return &fallbackLogger{name: l.name + "." + name, level: l.level}
}

func (l *fallbackLogger) enabled(lvl fallbackLevel) bool {
	return lvl >= l.level
}

func (l *fallbackLogger) print(level, msg string) {
	if l.name != "" {
		_, _ = fmt.Fprintf(os.Stderr, "[%s] [%s] %s\n", level, l.name, msg)
		return
	}
	_, _ = fmt.Fprintf(os.Stderr, "[%s] %s\n", level, msg)
}

func (l *fallbackLogger) printW(level, msg string, kv ...any) {
	if len(kv) == 0 {
		l.print(level, msg)
		return
	}
	l.print(level, fmt.Sprintf("%s %v", msg, kv))
}
