package logger

import (
	"fmt"
	"strings"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
)

// Level определяет уровень детализации и важности сообщений логирования.
type Level string

// String возвращает строковое представление уровня логирования.
func (l Level) String() string {
	return string(l)
}

// Validate проверяет корректность значения
func (l Level) Validate() error {
	switch l {
	case LevelDebug, LevelInfo, LevelWarn, LevelError, LevelFatal:
		return nil
	default:
		return errs.NewCommonError(fmt.Sprintf("invalid log level [%s]", l), nil)
	}
}

// Поддерживаемые уровни логирования в порядке возрастания критичности.
const (
	// LevelDebug предназначен для подробных отладочных трассировок при разработке и диагностике.
	LevelDebug Level = "debug"
	// LevelInfo предназначен для фиксации штатных бизнес-событий и этапов жизненного цикла сервиса.
	LevelInfo Level = "info"
	// LevelWarn предназначен для некритичных аномалий, ретраев и деградации второстепенных компонентов.
	LevelWarn Level = "warn"
	// LevelError предназначен для ошибок выполнения операций, требующих внимания инженеров.
	LevelError Level = "error"
	// LevelFatal предназначен для критических сбоев, делающих дальнейшую работу приложения невозможной.
	LevelFatal Level = "fatal"
)

// ParseLevel преобразует произвольную строку в типизированный Level без учёта регистра.
// Возвращает ошибку, если передано неизвестное значение уровня.
func ParseLevel(raw string) (Level, error) {
	switch strings.TrimSpace(strings.ToLower(raw)) {
	case "debug":
		return LevelDebug, nil
	case "error":
		return LevelError, nil
	case "info":
		return LevelInfo, nil
	case "warn", "warning":
		return LevelWarn, nil
	case "fatal":
		return LevelFatal, nil
	default:
		return "", errs.NewCommonError(fmt.Sprintf("unknown log level [%s]", raw), nil)
	}
}
