package config

import (
	"strings"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
)

// Шаблоны ключей конфигурации (YAML/JSON/TOML/ENV) для базовых учетных данных.
// В плейсхолдер %s подставляется префикс секции конфигурации (например, "db" или "broker").
const (
	TemplateKeyBasicCredsUsername string = "%s.username"
	TemplateKeyBasicCredsPassword string = "%s.password"
)

// BasicCredentialConfig содержит параметры конфигурации базовых учетных данных
// (имя пользователя и пароль) для аутентификации в клиентских подключениях.
type BasicCredentialConfig struct {
	// Username задаёт имя пользователя (логин) для аутентификации.
	Username string `mapstructure:"username" json:"username,omitempty" yaml:"username,omitempty" toml:"username,omitempty"`
	// Password задаёт пароль для аутентификации.
	Password string `mapstructure:"password" json:"password,omitempty" yaml:"password,omitempty" toml:"password,omitempty"`
}

// NewBasicCredentialConfig создает и инициализирует новый экземпляр конфигурации [BasicCredentialConfig]
// с явно заданными именем пользователя и паролем.
func NewBasicCredentialConfig(username string, password string) *BasicCredentialConfig {
	return &BasicCredentialConfig{
		Username: username,
		Password: password,
	}
}

// NewDefaultBasicCredentialConfig создает экземпляр конфигурации [BasicCredentialConfig]
// с пустыми значениями учетных данных по умолчанию.
func NewDefaultBasicCredentialConfig() *BasicCredentialConfig {
	return NewBasicCredentialConfig("", "")
}

// Validate проверяет корректность заполнения имени пользователя и пароля в конфигурации [BasicCredentialConfig].
//
// Возвращает ошибку валидации конфигурации, если экземпляр равен nil, а также если
// [BasicCredentialConfig.Username] или [BasicCredentialConfig.Password] пусты или состоят только из пробелов.
func (bc *BasicCredentialConfig) Validate() error {
	if bc == nil {
		return errs.NewConfigValidateError("basic credential", "", "config is nil", nil)
	}
	if strings.TrimSpace(bc.Username) == "" {
		return errs.NewConfigValidateError("basic credential", "username", "must not be empty", nil)
	}
	if strings.TrimSpace(bc.Password) == "" {
		return errs.NewConfigValidateError("basic credential", "password", "must not be empty", nil)
	}

	return nil
}
