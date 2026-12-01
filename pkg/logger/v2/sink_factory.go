package v2

// SinkFactory определяет фабричный контракт для валидации конфигурации и создания экземпляра Sink.
type SinkFactory interface {
	Validate() error
	Build() (Sink, error)
}
