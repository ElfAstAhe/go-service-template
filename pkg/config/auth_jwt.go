package config

import (
	"encoding/base64"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	pkghlpjwt "github.com/ElfAstAhe/go-service-template/pkg/helper/jwt"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
	"github.com/golang-jwt/jwt/v5"
)

// Шаблоны CLI-флагов подсистемы безопасности, шифрования и авторизации (IAM/Auth).
// В плейсхолдер %s подставляется префикс флагов (например, "auth" или "iam").
//
//nolint:gosec // G101 : auth jwt config flag templates
const (
	TemplateFlagAuthJWTEnabled       string = "%s-jwt"
	TemplateFlagAuthJWTSigningKey    string = "%s-signing-key"     // CLI-флаг ключа проверки JWT в кодировке Base64
	TemplateFlagAuthJWTPublicKeyPath string = "%s-public-key-path" // CLI-флаг пути к PEM-файлу публичного (или приватного) ключа
	TemplateFlagAuthJWTSigningMethod string = "%s-signing-method"  // CLI-флаг алгоритма подписи JWT (например, HS256, RS256)
	TemplateFlagAuthJWTLeeway        string = "%s-leeway"          // CLI-флаг допустимого расхождения часов (leeway) при валидации exp/nbf/iat
)

// Шаблоны строковых ключей конфигурации (Viper/YAML/JSON/TOML/ENV) подсистемы безопасности и IAM.
//
//nolint:gosec // G101 : auth jwt config key templates
const (
	TemplateKeyAuthJWTEnabled       string = "%s.enabled"
	TemplateKeyAuthJWTSigningKey    string = "%s.signing_key"
	TemplateKeyAuthJWTPublicKeyPath string = "%s.public_key_path"
	TemplateKeyAuthJWTSigningMethod string = "%s.signing_method"
	TemplateKeyAuthJWTLeeway        string = "%s.leeway"
)

// Значения по умолчанию для конфигурации проверки JWT-токенов (Prod-Ready конфигурация).
//
//nolint:gosec // G101 : dev/test default conf vals
const (
	// DefaultAuthJWTEnabled определяет активность JWT-аутентификации по умолчанию.
	DefaultAuthJWTEnabled bool = false
	// DefaultAuthJWTSigningKey задаёт тестовый Base64-ключ длиной 32 байта (256 бит) для dev/test окружений.
	DefaultAuthJWTSigningKey string = "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY="
	// DefaultAuthJWTSigningMethod задаёт ожидаемый алгоритм подписи токенов по умолчанию (HMAC-SHA256).
	DefaultAuthJWTSigningMethod string = "HS256"
	// DefaultAuthJWTLeeway задаёт допустимый временной зазор (clock skew) при проверке временных меток токена.
	DefaultAuthJWTLeeway time.Duration = 30 * time.Second
)

// AuthJWTConfig инкапсулирует параметры проверки цифровой подписи, алгоритмов и временных допусков
// для валидации входящих JWT-токенов в подсистеме аутентификации (IAM/Auth).
type AuthJWTConfig struct {
	// Enabled определяет, включена ли проверка JWT-токенов.
	Enabled bool `mapstructure:"enabled" json:"enabled,omitempty" yaml:"enabled,omitempty" toml:"enabled,omitempty"`

	// SigningKey задаёт секретный ключ (для HMAC) или публичный/приватный PEM-ключ в кодировке Base64.
	// Взаимоисключающее поле с [AuthJWTConfig.PublicKeyPath].
	SigningKey string `mapstructure:"signing_key" json:"signing_key,omitempty" yaml:"signing_key,omitempty" toml:"signing_key,omitempty"`

	// PublicKeyPath задаёт путь в файловой системе к PEM-файлу публичного (или приватного) ключа
	// для асимметричных алгоритмов (RSA, RSA-PSS, ECDSA, EdDSA).
	// Взаимоисключающее поле с [AuthJWTConfig.SigningKey].
	PublicKeyPath string `mapstructure:"public_key_path" json:"public_key_path,omitempty" yaml:"public_key_path,omitempty" toml:"public_key_path,omitempty"`

	// SigningMethod задаёт строковое имя ожидаемого алгоритма подписи (например, "HS256", "RS256", "ES256", "EdDSA").
	SigningMethod string `mapstructure:"signing_method" json:"signing_method,omitempty" yaml:"signing_method,omitempty" toml:"signing_method,omitempty"`

	// Leeway задаёт допустимый интервал расхождения системного времени при проверке exp, nbf и iat.
	Leeway time.Duration `mapstructure:"leeway" json:"leeway,omitempty" yaml:"leeway,omitempty" toml:"leeway,omitempty"`
}

var _ Validator = (*AuthJWTConfig)(nil)

// NewAuthJWTConfig создает и инициализирует новый экземпляр [AuthJWTConfig]
// с явно заданными параметрами ключа проверки, алгоритма подписи и допуска времени.
func NewAuthJWTConfig(
	enabled bool,
	signingKey string,
	publicKeyPath string,
	signingMethod string,
	leeway time.Duration,
) *AuthJWTConfig {
	return &AuthJWTConfig{
		Enabled:       enabled,
		SigningKey:    signingKey,
		PublicKeyPath: publicKeyPath,
		SigningMethod: signingMethod,
		Leeway:        leeway,
	}
}

// NewDefaultAuthJWTConfig создает экземпляр [AuthJWTConfig] со значениями по умолчанию
// ([DefaultAuthJWTEnabled], [DefaultAuthJWTSigningMethod], [DefaultAuthJWTLeeway])
// и пустыми полями ключей, требующими явного заполнения при включении аутентификации.
func NewDefaultAuthJWTConfig() *AuthJWTConfig {
	return NewAuthJWTConfig(
		DefaultAuthJWTEnabled,
		"",
		"",
		DefaultAuthJWTSigningMethod,
		DefaultAuthJWTLeeway,
	)
}

// ResolveKey извлекает сырые байты ключа проверки подписи из PEM-файла ([AuthJWTConfig.PublicKeyPath])
// либо декодирует Base64-строку из [AuthJWTConfig.SigningKey].
func (jac *AuthJWTConfig) ResolveKey() ([]byte, error) {
	if utils.IsNil(jac) {
		return nil, errs.NewConfigValidateError("jwt auth", "config", "config is nil", nil)
	}

	hasSigningKey := strings.TrimSpace(jac.SigningKey) != ""
	hasKeyPath := strings.TrimSpace(jac.PublicKeyPath) != ""

	switch {
	case hasSigningKey && hasKeyPath:
		return nil, errs.NewConfigValidateError("jwt auth", "signing_key", "signing_key and public_key_path are mutually exclusive", nil)
	case !hasSigningKey && !hasKeyPath:
		return nil, errs.NewConfigValidateError("jwt auth", "signing_key", "either signing_key or public_key_path is required", nil)
	case hasKeyPath:
		data, err := os.ReadFile(strings.TrimSpace(jac.PublicKeyPath))
		if err != nil {
			return nil, errs.NewConfigValidateError("jwt auth", "public_key_path", "failed to read public key file", err)
		}
		if len(data) == 0 {
			return nil, errs.NewConfigValidateError("jwt auth", "public_key_path", "public key file is empty", nil)
		}
		return data, nil
	default:
		decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(jac.SigningKey))
		if err != nil {
			return nil, errs.NewConfigValidateError("jwt auth", "signing_key", "must be valid base64 string", err)
		}
		if len(decoded) == 0 {
			return nil, errs.NewConfigValidateError("jwt auth", "signing_key", "decoded signing key must not be empty", nil)
		}
		return decoded, nil
	}
}

// Validate осуществляет семантическую и системную проверку параметров проверки JWT на этапе запуска (Bootstrap Phase).
//
// Если [AuthJWTConfig.Enabled] равно false, валидация пропускается.
// При включённой проверке гарантирует корректность алгоритма подписи, наличие и минимальную длину
// ключа (для HMAC), существование и непустоту файла ключа (для PEM) и неотрицательный [AuthJWTConfig.Leeway].
func (jac *AuthJWTConfig) Validate() error {
	if utils.IsNil(jac) {
		return errs.NewConfigValidateError("jwt auth", "config", "config is nil", nil)
	}
	if !jac.Enabled {
		return nil
	}

	method, err := pkghlpjwt.GetSigningMethod(jac.SigningMethod)
	if err != nil {
		return errs.NewConfigValidateError("jwt auth", "signing_method", "signing method validation failed", err)
	}

	rawKey, err := jac.ResolveKey()
	if err != nil {
		return err
	}

	if hmacMethod, ok := method.(*jwt.SigningMethodHMAC); ok {
		if strings.TrimSpace(jac.PublicKeyPath) != "" {
			return errs.NewConfigValidateError("jwt auth", "public_key_path", "public_key_path is not supported for HMAC signing methods, use signing_key", nil)
		}
		if minLen := hmacMethod.Hash.Size(); len(rawKey) < minLen {
			return errs.NewConfigValidateError("jwt auth", "signing_key", fmt.Sprintf("decoded HMAC key length (%d bytes) must be at least %d bytes for %s", len(rawKey), minLen, hmacMethod.Alg()), nil)
		}
	}

	if jac.Leeway < 0 {
		return errs.NewConfigValidateError("jwt auth", "leeway", "must be greater than or equal to 0", nil)
	}

	return nil
}

// DefaultAuthJWTSettingsBuilder создает построитель настроек [SettingsBuilder] для опциональных
// параметров JWT-аутентификации (enabled, signing_key, signing_method, leeway) со значениями по умолчанию.
func DefaultAuthJWTSettingsBuilder(keyPrefix, flagPrefix string) *SettingsBuilder {
	return NewSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeyAuthJWTEnabled, TemplateFlagAuthJWTEnabled, DefaultAuthJWTEnabled, "%s use jwt auth").
		WithTemplated(TemplateKeyAuthJWTSigningKey, TemplateFlagAuthJWTSigningKey, DefaultAuthJWTSigningKey, "%s base64 JWT signing/verify key").
		WithTemplated(TemplateKeyAuthJWTSigningMethod, TemplateFlagAuthJWTSigningMethod, DefaultAuthJWTSigningMethod, "%s JWT signing method").
		WithTemplated(TemplateKeyAuthJWTLeeway, TemplateFlagAuthJWTLeeway, DefaultAuthJWTLeeway, "%s JWT leeway time interval")
}

// FullAuthJWTSettingsBuilder расширяет [DefaultAuthJWTSettingsBuilder] параметром пути к PEM-файлу
// публичного ключа ([TemplateKeyAuthJWTPublicKeyPath]) для полной регистрации параметров JWT-аутентификации.
func FullAuthJWTSettingsBuilder(keyPrefix, flagPrefix string) *SettingsBuilder {
	return DefaultAuthJWTSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeyAuthJWTPublicKeyPath, TemplateFlagAuthJWTPublicKeyPath, "", "%s JWT public key PEM file path")
}
