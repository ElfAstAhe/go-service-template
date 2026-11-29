package v2

// SinkFactoryBuilderFunc определяет билдер фабрики SinkFactory
type SinkFactoryBuilderFunc func() SinkFactory

// SinkFactory определяет фабричный контракт для валидации конфигурации и создания экземпляра Sink.
type SinkFactory interface {
	Validate() error
	Build() (Sink, error)
}
