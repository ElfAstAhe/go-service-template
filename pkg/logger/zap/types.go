package zap

import (
	"fmt"
	"strings"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
)

// Environment определяет окружение выполнения приложения и управляет профилем кодирования логов.
type Environment string

// Поддерживаемые окружения логирования.
const (
	// EnvDevelopment задаёт профиль разработки с человекочитаемым форматом и расширенной диагностикой.
	EnvDevelopment Environment = "development"
	// EnvTest задаёт тестовый профиль логирования.
	EnvTest Environment = "test"
	// EnvProduction задаёт продакшен-профиль с компактным представлением записей.
	EnvProduction Environment = "production"
)

// String возвращает строковое представление окружения.
func (e Environment) String() string {
	return string(e)
}

// Validate проверяет, что значение окружения входит в список поддерживаемых.
func (e Environment) Validate() error {
	switch e {
	case EnvDevelopment, EnvTest, EnvProduction:
		return nil
	default:
		return errs.NewCommonError(fmt.Sprintf("invalid log env [%s]", string(e)), nil)
	}
}

// ParseEnvironment преобразует строковое значение (включая сокращения dev, tst, prod)
// в типизированный [Environment] без учёта регистра.
// Возвращает ошибку, если передано неизвестное окружение.
func ParseEnvironment(env string) (Environment, error) {
	switch strings.TrimSpace(strings.ToLower(env)) {
	case "development", "dev":
		return EnvDevelopment, nil
	case "test", "tst":
		return EnvTest, nil
	case "production", "prod":
		return EnvProduction, nil
	default:
		return "", errs.NewCommonError(fmt.Sprintf("invalid log env [%s]", env), nil)
	}
}

// TimeEncoderName определяет формат сериализации временных меток в записях лога.
type TimeEncoderName string

// Поддерживаемые форматы сериализации временных меток.
const (
	// TimeEncoderNameDefault использует кодировщик времени по умолчанию для выбранного окружения.
	TimeEncoderNameDefault TimeEncoderName = "DEFAULT"
	// TimeEncoderNameRFC3339 сериализует время в формате RFC3339 с точностью до секунд.
	TimeEncoderNameRFC3339 TimeEncoderName = "RFC3339"
	// TimeEncoderNameRFC3339Nano сериализует время в формате RFC3339 с точностью до наносекунд.
	TimeEncoderNameRFC3339Nano TimeEncoderName = "RFC3339NANO"
	// TimeEncoderNameISO8601 сериализует время в формате ISO8601 с точностью до миллисекунд.
	TimeEncoderNameISO8601 TimeEncoderName = "ISO8601"
	// TimeEncoderNameMillis сериализует время в виде количества миллисекунд с начала эпохи Unix.
	TimeEncoderNameMillis TimeEncoderName = "MILLIS"
	// TimeEncoderNameNanos сериализует время в виде количества наносекунд с начала эпохи Unix.
	TimeEncoderNameNanos TimeEncoderName = "NANOS"
	// TimeEncoderNameEpoch сериализует время в виде секунд с плавающей точкой с начала эпохи Unix.
	TimeEncoderNameEpoch TimeEncoderName = "EPOCH"
)

// String возвращает строковое представление формата сериализации времени.
func (ten TimeEncoderName) String() string {
	return string(ten)
}

// Validate проверяет, что формат сериализации времени входит в список поддерживаемых.
func (ten TimeEncoderName) Validate() error {
	switch ten {
	case TimeEncoderNameDefault, TimeEncoderNameRFC3339, TimeEncoderNameRFC3339Nano,
		TimeEncoderNameISO8601, TimeEncoderNameMillis, TimeEncoderNameNanos, TimeEncoderNameEpoch:
		return nil
	default:
		return errs.NewCommonError(fmt.Sprintf("invalid time encoder name [%s]", ten), nil)
	}
}

// ParseTimeEncoderName преобразует произвольную строку в типизированный [TimeEncoderName]
// без учёта регистра. Возвращает ошибку, если передано неизвестное значение.
func ParseTimeEncoderName(raw string) (TimeEncoderName, error) {
	switch strings.TrimSpace(strings.ToUpper(raw)) {
	case "DEFAULT":
		return TimeEncoderNameDefault, nil
	case "RFC3339":
		return TimeEncoderNameRFC3339, nil
	case "RFC3339NANO":
		return TimeEncoderNameRFC3339Nano, nil
	case "ISO8601":
		return TimeEncoderNameISO8601, nil
	case "MILLIS":
		return TimeEncoderNameMillis, nil
	case "NANOS":
		return TimeEncoderNameNanos, nil
	case "EPOCH":
		return TimeEncoderNameEpoch, nil
	default:
		return "", errs.NewCommonError(fmt.Sprintf("invalid time encoder name [%s]", raw), nil)
	}
}

// EncoderName определяет формат сериализации выходных записей лога.
type EncoderName string

// Поддерживаемые форматы вывода логов.
const (
	// EncoderDefault использует кодировщик по умолчанию ([EncoderConsole]).
	EncoderDefault EncoderName = "default"
	// EncoderJSON сериализует каждую запись лога в структурированный JSON-объект для систем агрегации (Loki, ELK).
	EncoderJSON EncoderName = "json"
	// EncoderConsole форматирует записи в компактный человекочитаемый текстовый вид.
	EncoderConsole EncoderName = "console"
)

// String возвращает строковое представление формата сериализации.
func (en EncoderName) String() string {
	return string(en)
}

// Validate проверяет, что формат сериализации логов входит в список поддерживаемых.
func (en EncoderName) Validate() error {
	switch en {
	case EncoderDefault, EncoderJSON, EncoderConsole:
		return nil
	default:
		return errs.NewCommonError(fmt.Sprintf("invalid log encoder [%s]", en), nil)
	}
}

// ParseEncoderName преобразует произвольную строку (включая сокращение def)
// в типизированный [EncoderName] без учёта регистра.
// Возвращает ошибку, если передано неизвестное значение формата.
func ParseEncoderName(raw string) (EncoderName, error) {
	switch strings.TrimSpace(strings.ToLower(raw)) {
	case "json":
		return EncoderJSON, nil
	case "console":
		return EncoderConsole, nil
	case "default", "def":
		return EncoderDefault, nil
	default:
		return "", errs.NewCommonError(fmt.Sprintf("unknown log encoder [%s]", raw), nil)
	}
}
