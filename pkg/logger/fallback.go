package logger

import (
	"fmt"
	"os"
)

// fallbackLogger обеспечивает не-nil реализацию [Logger] до вызова [InitStartUp] или [Init]
// и после вызова [Close], предотвращая паники в тестах и при завершении приложения.
type fallbackLogger struct {
	name string
}

func newFallbackLogger() Logger {
	return &fallbackLogger{}
}

func (l *fallbackLogger) Info(args ...any)  { l.print("INFO", fmt.Sprint(args...)) }
func (l *fallbackLogger) Debug(args ...any) { l.print("DEBUG", fmt.Sprint(args...)) }
func (l *fallbackLogger) Error(args ...any) { l.print("ERROR", fmt.Sprint(args...)) }
func (l *fallbackLogger) Warn(args ...any)  { l.print("WARN", fmt.Sprint(args...)) }
func (l *fallbackLogger) Infof(format string, args ...any) {
	l.print("INFO", fmt.Sprintf(format, args...))
}
func (l *fallbackLogger) Debugf(format string, args ...any) {
	l.print("DEBUG", fmt.Sprintf(format, args...))
}
func (l *fallbackLogger) Errorf(format string, args ...any) {
	l.print("ERROR", fmt.Sprintf(format, args...))
}
func (l *fallbackLogger) Warnf(format string, args ...any) {
	l.print("WARN", fmt.Sprintf(format, args...))
}
func (l *fallbackLogger) InfoW(msg string, kv ...any)  { l.printW("INFO", msg, kv...) }
func (l *fallbackLogger) WarnW(msg string, kv ...any)  { l.printW("WARN", msg, kv...) }
func (l *fallbackLogger) ErrorW(msg string, kv ...any) { l.printW("ERROR", msg, kv...) }
func (l *fallbackLogger) DebugW(msg string, kv ...any) { l.printW("DEBUG", msg, kv...) }

func (l *fallbackLogger) GetLogger(name string) Logger {
	if name == "" {
		return l
	}
	if l.name == "" {
		return &fallbackLogger{name: name}
	}

	return &fallbackLogger{name: l.name + "." + name}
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
