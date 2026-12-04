package logger

// Sink определяет абстрактный контракт приёмника логов на верхнем уровне ядра.
type Sink interface {
	Initialize() error
	Close() error
}
