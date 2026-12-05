package logger

import (
	"io"
	"sync"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

var (
	mu            sync.RWMutex
	defaultLogger Logger = newFallbackLogger()
	currentLogger Logger = defaultLogger
)

// Init создает новый экземпляр логгера с помощью переданных опций [Option],
// атомарно устанавливает его в качестве текущего глобального логгера и корректно
// закрывает предыдущий активный экземпляр, если он реализует [io.Closer] и не является
// резервным логгером по умолчанию.
//
// Метод потокобезопасен и обычно вызывается один раз при старте приложения
// на этапе инициализации инфраструктурного слоя.
func Init(options ...Option) error {
	lg, err := loggerFactory(options...)
	if err != nil {
		return errs.NewCommonError("init logger failed", err)
	}

	mu.Lock()
	prev := currentLogger
	currentLogger = lg
	mu.Unlock()

	if !utils.IsNil(prev) && prev != lg && prev != defaultLogger {
		if toClose, ok := prev.(io.Closer); ok {
			if err := toClose.Close(); err != nil {
				return errs.NewCommonError("close previous logger failed", err)
			}
		}
	}

	return nil
}

// GetLogger возвращает текущий активный экземпляр [Logger].
//
// Если параметр name не пустой, возвращается дочерний именованный логгер
// (обычно с добавленным полем компонента/подсистемы). Если name пуст,
// возвращается корневой активный логгер. Если логгер ещё не был инициализирован
// через [Init], возвращается резервный логгер по умолчанию.
func GetLogger(name string) Logger {
	mu.RLock()
	lg := currentLogger
	mu.RUnlock()

	if utils.IsNil(lg) {
		lg = defaultLogger
	}
	if name == "" {
		return lg
	}

	return lg.GetLogger(name)
}

// Close сбрасывает текущий активный логгер обратно на резервный логгер по умолчанию
// и освобождает ресурсы предыдущего логгера (сбрасывает буферы, закрывает файлы),
// если он реализует интерфейс [io.Closer].
//
// Рекомендуется вызывать при завершении работы приложения (graceful shutdown).
func Close() error {
	mu.Lock()
	prev := currentLogger
	currentLogger = defaultLogger
	mu.Unlock()

	if !utils.IsNil(prev) && prev != defaultLogger {
		if toClose, ok := prev.(io.Closer); ok {
			if err := toClose.Close(); err != nil {
				return errs.NewCommonError("close logger failed", err)
			}
		}
	}

	return nil
}
