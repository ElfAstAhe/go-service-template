package auth

import (
	"encoding/base64"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/ElfAstAhe/go-service-template/pkg/config"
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
	TemplateFlagJWTEnabled       string = "%s-jwt"
	TemplateFlagJWTSigningKey    string = "%s-signing-key"     // CLI-флаг ключа проверки JWT в кодировке Base64
	TemplateFlagJWTPublicKeyPath string = "%s-public-key-path" // CLI-флаг пути к PEM-файлу публичного (или приватного) ключа
	TemplateFlagJWTSigningMethod string = "%s-signing-method"  // CLI-флаг алгоритма подписи JWT (например, HS256, RS256)
	TemplateFlagJWTLeeway        string = "%s-leeway"          // CLI-флаг допустимого расхождения часов (leeway) при валидации exp/nbf/iat
)

// Шаблоны строковых ключей конфигурации (Viper/YAML/JSON/TOML/ENV) подсистемы безопасности и IAM.
//
//nolint:gosec // G101 : auth jwt config key templates
const (
	TemplateKeyJWTEnabled       string = "%s.enabled"
	TemplateKeyJWTSigningKey    string = "%s.signing_key"
	TemplateKeyJWTPublicKeyPath string = "%s.public_key_path"
	TemplateKeyJWTSigningMethod string = "%s.signing_method"
	TemplateKeyJWTLeeway        string = "%s.leeway"
)

// Значения по умолчанию для конфигурации проверки JWT-токенов (Prod-Ready конфигурация).
//
//nolint:gosec // G101 : dev/test default conf vals
const (
	// DefaultJWTEnabled определяет активность JWT-аутентификации по умолчанию.
	DefaultJWTEnabled bool = false
	// DefaultJWTSigningKey задаёт тестовый Base64-ключ длиной 32 байта (256 бит) для dev/test окружений.
	DefaultJWTSigningKey string = "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY="
	// DefaultJWTSigningMethod задаёт ожидаемый алгоритм подписи токенов по умолчанию (HMAC-SHA256).
	DefaultJWTSigningMethod string = "HS256"
	// DefaultJWTLeeway задаёт допустимый временной зазор (clock skew) при проверке временных меток токена.
	DefaultJWTLeeway time.Duration = 30 * time.Second
)

// JWTConfig инкапсулирует параметры проверки цифровой подписи, алгоритмов и временных допусков
// для валидации входящих JWT-токенов в подсистеме аутентификации (IAM/Auth).
type JWTConfig struct {
	// Enabled определяет, включена ли проверка JWT-токенов.
	Enabled bool `mapstructure:"enabled" json:"enabled,omitempty" yaml:"enabled,omitempty" toml:"enabled,omitempty"`

	// SigningKey задаёт секретный ключ (для HMAC) или публичный/приватный PEM-ключ в кодировке Base64.
	// Взаимоисключающее поле с [JWTConfig.PublicKeyPath].
	SigningKey string `mapstructure:"signing_key" json:"signing_key,omitempty" yaml:"signing_key,omitempty" toml:"signing_key,omitempty"`

	// PublicKeyPath задаёт путь в файловой системе к PEM-файлу публичного (или приватного) ключа
	// для асимметричных алгоритмов (RSA, RSA-PSS, ECDSA, EdDSA).
	// Взаимоисключающее поле с [JWTConfig.SigningKey].
	PublicKeyPath string `mapstructure:"public_key_path" json:"public_key_path,omitempty" yaml:"public_key_path,omitempty" toml:"public_key_path,omitempty"`

	// SigningMethod задаёт строковое имя ожидаемого алгоритма подписи (например, "HS256", "RS256", "ES256", "EdDSA").
	SigningMethod string `mapstructure:"signing_method" json:"signing_method,omitempty" yaml:"signing_method,omitempty" toml:"signing_method,omitempty"`

	// Leeway задаёт допустимый интервал расхождения системного времени при проверке exp, nbf и iat.
	Leeway time.Duration `mapstructure:"leeway" json:"leeway,omitempty" yaml:"leeway,omitempty" toml:"leeway,omitempty"`
}

var _ config.Validator = (*JWTConfig)(nil)

// NewJWTConfig создает и инициализирует новый экземпляр [JWTConfig]
// с явно заданными параметрами ключа проверки, алгоритма подписи и допуска времени.
func NewJWTConfig(
	enabled bool,
	signingKey string,
	publicKeyPath string,
	signingMethod string,
	leeway time.Duration,
) *JWTConfig {
	return &JWTConfig{
		Enabled:       enabled,
		SigningKey:    signingKey,
		PublicKeyPath: publicKeyPath,
		SigningMethod: signingMethod,
		Leeway:        leeway,
	}
}

// NewDefaultJWTConfig создает экземпляр [JWTConfig] со значениями по умолчанию
// ([DefaultAuthJWTEnabled], [DefaultAuthJWTSigningMethod], [DefaultAuthJWTLeeway])
// и пустыми полями ключей, требующими явного заполнения при включении аутентификации.
func NewDefaultJWTConfig() *JWTConfig {
	return NewJWTConfig(
		DefaultJWTEnabled,
		"",
		"",
		DefaultJWTSigningMethod,
		DefaultJWTLeeway,
	)
}

// ResolveKey извлекает сырые байты ключа проверки подписи из PEM-файла ([JWTConfig.PublicKeyPath])
// либо декодирует Base64-строку из [JWTConfig.SigningKey].
func (jac *JWTConfig) ResolveKey() ([]byte, error) {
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
// Если [JWTConfig.Enabled] равно false, валидация пропускается.
// При включённой проверке гарантирует корректность алгоритма подписи, наличие и минимальную длину
// ключа (для HMAC), существование и непустоту файла ключа (для PEM) и неотрицательный [JWTConfig.Leeway].
func (jac *JWTConfig) Validate() error {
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

// DefaultJWTSettingsBuilder создает построитель настроек [SettingsBuilder] для опциональных
// параметров JWT-аутентификации (enabled, signing_key, signing_method, leeway) со значениями по умолчанию.
func DefaultJWTSettingsBuilder(keyPrefix, flagPrefix string) *config.SettingsBuilder {
	return config.NewSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeyJWTEnabled, TemplateFlagJWTEnabled, DefaultJWTEnabled, "%s use jwt auth").
		WithTemplated(TemplateKeyJWTSigningKey, TemplateFlagJWTSigningKey, DefaultJWTSigningKey, "%s base64 JWT signing/verify key").
		WithTemplated(TemplateKeyJWTSigningMethod, TemplateFlagJWTSigningMethod, DefaultJWTSigningMethod, "%s JWT signing method").
		WithTemplated(TemplateKeyJWTLeeway, TemplateFlagJWTLeeway, DefaultJWTLeeway, "%s JWT leeway time interval")
}

// FullJWTSettingsBuilder расширяет [DefaultJWTSettingsBuilder] параметром пути к PEM-файлу
// публичного ключа ([TemplateKeyAuthJWTPublicKeyPath]) для полной регистрации параметров JWT-аутентификации.
func FullJWTSettingsBuilder(keyPrefix, flagPrefix string) *config.SettingsBuilder {
	return DefaultJWTSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeyJWTPublicKeyPath, TemplateFlagJWTPublicKeyPath, "", "%s JWT public key PEM file path")
}
