package zap

import (
	"go.uber.org/zap/zapcore"
)

// coreProvider определяет внутренний контракт приёмников логов драйвера zap,
// предоставляющих сконфигурированное ядро zapcore.Core для объединения через zapcore.NewTee
// и освобождения ресурсов при завершении работы.
type coreProvider interface {
	// Core возвращает инициализированное ядро zapcore.Core приёмника.
	Core() zapcore.Core
	// Close сбрасывает буферы и освобождает ресурсы, связанные с приёмником.
	Close() error
}
