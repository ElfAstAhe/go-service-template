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

// Шаблоны CLI-флагов для параметров генерации JWT-токенов.
// В плейсхолдер %s подставляется префикс флагов (например, "jwt" или "auth-jwt").
//
//nolint:gosec // G101 : jwt config flag templates
const (
	TemplateFlagJWTFactorySigningKey     string = "%s-signing-key"
	TemplateFlagJWTFactoryPrivateKeyPath string = "%s-private-key-path"
	TemplateFlagJWTFactorySigningMethod  string = "%s-signing-method"
	TemplateFlagJWTFactoryIssuer         string = "%s-issuer"
	TemplateFlagJWTFactoryAudiences      string = "%s-audiences"
	TemplateFlagJWTFactoryExpireInterval string = "%s-expire-interval"
)

// Шаблоны строковых ключей конфигурации (Viper/YAML/JSON/TOML/ENV) для параметров фабрики JWT-токенов.
//
//nolint:gosec // G101 : jwt config key templates
const (
	TemplateKeyJWTFactorySigningKey     string = "%s.signing_key"
	TemplateKeyJWTFactoryPrivateKeyPath string = "%s.private_key_path"
	TemplateKeyJWTFactorySigningMethod  string = "%s.signing_method"
	TemplateKeyJWTFactoryIssuer         string = "%s.issuer"
	TemplateKeyJWTFactoryAudiences      string = "%s.audiences"
	TemplateKeyJWTFactoryExpireInterval string = "%s.expire_interval"
)

// Значения по умолчанию для конфигурации фабрики JWT-токенов.
//
//nolint:gosec // G101 : dev/test default conf vals
const (
	// DefaultJWTFactorySigningKey задаёт тестовый Base64-ключ длиной 32 байта (256 бит) для dev/test окружений.
	DefaultJWTFactorySigningKey string = "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY="
	// DefaultJWTFactorySigningMethod задаёт алгоритм подписи токенов по умолчанию (HMAC-SHA256).
	DefaultJWTFactorySigningMethod string = "HS256"
	// DefaultJWTFactoryExpireInterval задаёт время жизни выпускаемого JWT-токена по умолчанию.
	DefaultJWTFactoryExpireInterval time.Duration = 15 * time.Minute
)

// JWTFactoryConfig содержит параметры конфигурации фабрики для выпуска и подписи JWT-токенов.
type JWTFactoryConfig struct {
	// SigningKey задаёт секретный ключ (для HMAC) или приватный PEM-ключ в кодировке Base64.
	// Взаимоисключающее поле с [JWTFactoryConfig.PrivateKeyPath].
	SigningKey string `mapstructure:"signing_key" json:"signing_key,omitempty" yaml:"signing_key,omitempty" toml:"signing_key,omitempty"`

	// PrivateKeyPath задаёт путь к файлу приватного PEM-ключа (для асимметричных алгоритмов RSA, ECDSA, EdDSA).
	// Взаимоисключающее поле с [JWTFactoryConfig.SigningKey].
	PrivateKeyPath string `mapstructure:"private_key_path" json:"private_key_path,omitempty" yaml:"private_key_path,omitempty" toml:"private_key_path,omitempty"`

	// SigningMethod задаёт строковое имя алгоритма подписи (например, "HS256", "RS256", "ES256", "EdDSA").
	SigningMethod string `mapstructure:"signing_method" json:"signing_method,omitempty" yaml:"signing_method,omitempty" toml:"signing_method,omitempty"`

	// Issuer задаёт идентификатор выпускающего центра/сервиса (claim "iss").
	Issuer string `mapstructure:"issuer" json:"issuer,omitempty" yaml:"issuer,omitempty" toml:"issuer,omitempty"`

	// Audiences содержит перечень целевых получателей (claim "aud") по умолчанию.
	Audiences []string `mapstructure:"audiences" json:"audiences,omitempty" yaml:"audiences,omitempty" toml:"audiences,omitempty"`

	// ExpireInterval задаёт длительность срока действия выпускаемого JWT-токена (claim "exp").
	ExpireInterval time.Duration `mapstructure:"expire_interval" json:"expire_interval,omitempty" yaml:"expire_interval,omitempty" toml:"expire_interval,omitempty"`
}

var _ config.Validator = (*JWTFactoryConfig)(nil)

// NewJWTFactoryConfig создает и инициализирует новый экземпляр [JWTFactoryConfig]
// с явно заданными параметрами ключа, алгоритма подписи, издателя, получателей и времени жизни токена.
func NewJWTFactoryConfig(
	signingKey string,
	privateKeyPath string,
	signingMethod string,
	issuer string,
	audiences []string,
	expireInterval time.Duration,
) *JWTFactoryConfig {
	return &JWTFactoryConfig{
		SigningKey:     signingKey,
		PrivateKeyPath: privateKeyPath,
		SigningMethod:  signingMethod,
		Issuer:         issuer,
		Audiences:      audiences,
		ExpireInterval: expireInterval,
	}
}

// NewDefaultJWTFactoryConfig создает экземпляр [JWTFactoryConfig] со значениями по умолчанию
// ([DefaultJWTFactorySigningMethod], [DefaultJWTFactoryExpireInterval]) и пустыми обязательными
// параметрами ключа и издателя, требующими явного заполнения.
func NewDefaultJWTFactoryConfig() *JWTFactoryConfig {
	return NewJWTFactoryConfig(
		"",
		"",
		DefaultJWTFactorySigningMethod,
		"",
		[]string{},
		DefaultJWTFactoryExpireInterval,
	)
}

// ResolveKey извлекает сырые байты ключа подписи из файла ([JWTFactoryConfig.PrivateKeyPath])
// либо декодирует Base64-строку из [JWTFactoryConfig.SigningKey].
func (fc *JWTFactoryConfig) ResolveKey() ([]byte, error) {
	if utils.IsNil(fc) {
		return nil, errs.NewConfigValidateError("jwt factory", "config", "config is nil", nil)
	}

	hasSigningKey := strings.TrimSpace(fc.SigningKey) != ""
	hasKeyPath := strings.TrimSpace(fc.PrivateKeyPath) != ""

	switch {
	case hasSigningKey && hasKeyPath:
		return nil, errs.NewConfigValidateError("jwt factory", "signing_key", "signing_key and private_key_path are mutually exclusive", nil)
	case !hasSigningKey && !hasKeyPath:
		return nil, errs.NewConfigValidateError("jwt factory", "signing_key", "either signing_key or private_key_path is required", nil)
	case hasKeyPath:
		data, err := os.ReadFile(strings.TrimSpace(fc.PrivateKeyPath))
		if err != nil {
			return nil, errs.NewConfigValidateError("jwt factory", "private_key_path", "failed to read private key file", err)
		}
		if len(data) == 0 {
			return nil, errs.NewConfigValidateError("jwt factory", "private_key_path", "private key file is empty", nil)
		}
		return data, nil
	default:
		decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(fc.SigningKey))
		if err != nil {
			return nil, errs.NewConfigValidateError("jwt factory", "signing_key", "must be valid base64 string", err)
		}
		if len(decoded) == 0 {
			return nil, errs.NewConfigValidateError("jwt factory", "signing_key", "decoded signing key must not be empty", nil)
		}
		return decoded, nil
	}
}

// Validate осуществляет семантическую проверку параметров конфигурации фабрики JWT-токенов
// на этапе запуска микросервиса (Bootstrap Phase), включая декодирование/чтение ключа
// и проверку его минимальной криптографической длины для HMAC.
func (fc *JWTFactoryConfig) Validate() error {
	if utils.IsNil(fc) {
		return errs.NewConfigValidateError("jwt factory", "config", "config is nil", nil)
	}

	method, err := pkghlpjwt.GetSigningMethod(fc.SigningMethod)
	if err != nil {
		return errs.NewConfigValidateError("jwt factory", "signing_method", "signing method validation failed", err)
	}

	rawKey, err := fc.ResolveKey()
	if err != nil {
		return err
	}

	if hmacMethod, ok := method.(*jwt.SigningMethodHMAC); ok {
		if strings.TrimSpace(fc.PrivateKeyPath) != "" {
			return errs.NewConfigValidateError("jwt factory", "private_key_path", "private_key_path is not supported for HMAC signing methods, use signing_key", nil)
		}
		if minLen := hmacMethod.Hash.Size(); len(rawKey) < minLen {
			return errs.NewConfigValidateError("jwt factory", "signing_key", fmt.Sprintf("decoded HMAC key length (%d bytes) must be at least %d bytes for %s", len(rawKey), minLen, hmacMethod.Alg()), nil)
		}
	}

	if strings.TrimSpace(fc.Issuer) == "" {
		return errs.NewConfigValidateError("jwt factory", "issuer", "is required", nil)
	}
	if fc.ExpireInterval <= 0 {
		return errs.NewConfigValidateError("jwt factory", "expire_interval", "must be greater than 0", nil)
	}

	return nil
}

// DefaultJWTFactorySettingsBuilder создает построитель настроек [SettingsBuilder] для опциональных
// параметров фабрики JWT-токенов (signing_key, signing_method, expire_interval) со значениями по умолчанию.
func DefaultJWTFactorySettingsBuilder(keyPrefix, flagPrefix string) *config.SettingsBuilder {
	return config.NewSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeyJWTFactorySigningKey, TemplateFlagJWTFactorySigningKey, DefaultJWTFactorySigningKey, "%s base64 signing key").
		WithTemplated(TemplateKeyJWTFactorySigningMethod, TemplateFlagJWTFactorySigningMethod, DefaultJWTFactorySigningMethod, "%s signing method").
		WithTemplated(TemplateKeyJWTFactoryExpireInterval, TemplateFlagJWTFactoryExpireInterval, DefaultJWTFactoryExpireInterval, "%s expire interval")
}

// FullJWTFactorySettingsBuilder расширяет [DefaultJWTFactorySettingsBuilder] параметрами пути к приватному ключу,
// издателя и целевых получателей (private_key_path, issuer, audiences) для полной регистрации параметров JWT.
func FullJWTFactorySettingsBuilder(keyPrefix, flagPrefix string) *config.SettingsBuilder {
	return DefaultJWTFactorySettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeyJWTFactoryPrivateKeyPath, TemplateFlagJWTFactoryPrivateKeyPath, "", "%s private key PEM file path").
		WithTemplated(TemplateKeyJWTFactoryIssuer, TemplateFlagJWTFactoryIssuer, "", "%s issuer").
		WithTemplated(TemplateKeyJWTFactoryAudiences, TemplateFlagJWTFactoryAudiences, []string{}, `%s audiences, comma separated, like: "service1,service2,serviceN"`)
}
