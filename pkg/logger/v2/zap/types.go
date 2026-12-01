package zap

import (
	"fmt"
	"strings"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
)

type Environment string

func (e Environment) String() string {
	return string(e)
}

func (e Environment) Validate() error {
	switch e {
	case EnvDevelopment, EnvTest, EnvProduction:
		return nil
	default:
		return errs.NewCommonError(fmt.Sprintf("invalid log env [%s]", string(e)), nil)
	}
}

const (
	EnvDevelopment Environment = "development"
	EnvTest        Environment = "test"
	EnvProduction  Environment = "production"
)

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

type TimeEncoderName string

func (ten TimeEncoderName) String() string {
	return string(ten)
}

func (ten TimeEncoderName) Validate() error {
	switch ten {
	case TimeEncoderNameRFC3339, TimeEncoderNameRFC3339Nano, TimeEncoderNameISO8601, TimeEncoderNameMillis, TimeEncoderNameNanos, TimeEncoderEpoch:
		return nil
	default:
		return errs.NewCommonError(fmt.Sprintf("invalid time encoder name [%s]", ten), nil)
	}
}

const (
	TimeEncoderNameDefault     TimeEncoderName = "DEFAULT"
	TimeEncoderNameRFC3339     TimeEncoderName = "RFC3339"
	TimeEncoderNameRFC3339Nano TimeEncoderName = "RFC3339NANO"
	TimeEncoderNameISO8601     TimeEncoderName = "ISO8601"
	TimeEncoderNameMillis      TimeEncoderName = "MILLIS"
	TimeEncoderNameNanos       TimeEncoderName = "NANOS"
	TimeEncoderEpoch           TimeEncoderName = "EPOCH"
)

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
		return TimeEncoderEpoch, nil
	default:
		return "", errs.NewCommonError(fmt.Sprintf("invalid time encoder name [%s]", raw), nil)
	}
}

// EncoderName определяет формат сериализации выходных записей лога.
type EncoderName string

// String возвращает строковое представление формата сериализации.
func (en EncoderName) String() string {
	return string(en)
}

// Validate проверяет корректность значения
func (en EncoderName) Validate() error {
	switch en {
	case EncoderJSON, EncoderConsole:
		return nil
	default:
		return errs.NewCommonError(fmt.Sprintf("invalid log encoder [%s]", en), nil)
	}
}

// Поддерживаемые форматы вывода логов.
const (
	// EncoderJSON сериализует каждую запись лога в структурированный JSON-объект для систем агрегации (Loki, ELK).
	EncoderJSON EncoderName = "json"
	// EncoderConsole форматирует записи в компактный человекочитаемый текстовый вид.
	EncoderConsole EncoderName = "console"
)

// ParseEncoderName преобразует произвольную строку в типизированный Format без учёта регистра.
// Возвращает ошибку, если передано неизвестное значение формата.
func ParseEncoderName(raw string) (EncoderName, error) {
	switch strings.TrimSpace(strings.ToLower(raw)) {
	case "json":
		return EncoderJSON, nil
	case "console":
		return EncoderConsole, nil
	default:
		return "", errs.NewCommonError(fmt.Sprintf("unknown log encoder [%s]", raw), nil)
	}
}
