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

// Init инициализирует глобальный логгер на основе переданных опций,
// переключает на него активный логгер и закрывает предыдущий экземпляр (если он был).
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
