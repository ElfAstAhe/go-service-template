package v2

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
		return LevelDebug, errs.NewCommonError(fmt.Sprintf("unknown log level [%s]", raw), nil)
	}
}

// Format определяет формат сериализации выходных записей лога.
type Format string

// String возвращает строковое представление формата сериализации.
func (f Format) String() string {
	return string(f)
}

// Поддерживаемые форматы вывода логов.
const (
	// FormatJSON сериализует каждую запись лога в структурированный JSON-объект для систем агрегации (Loki, ELK).
	FormatJSON Format = "json"
	// FormatConsole форматирует записи в компактный человекочитаемый текстовый вид.
	FormatConsole Format = "console"
)

// ParseFormat преобразует произвольную строку в типизированный Format без учёта регистра.
// Возвращает ошибку, если передано неизвестное значение формата.
func ParseFormat(raw string) (Format, error) {
	switch strings.TrimSpace(strings.ToLower(raw)) {
	case "json":
		return FormatJSON, nil
	case "console":
		return FormatConsole, nil
	default:
		return FormatJSON, errs.NewCommonError(fmt.Sprintf("unknown log format [%s]", raw), nil)
	}
}
