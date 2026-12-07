package jwt

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// TokenIDBuilderFunc определяет сигнатуру функции генерации уникальных идентификаторов токенов (claim "jti").
type TokenIDBuilderFunc func() (string, error)

// AudienceProviderFunc определяет сигнатуру функции динамического получения списка целевых
// получателей токена (claim "aud") при формировании утверждений JWT.
type AudienceProviderFunc func() ([]string, error)

// Factory реализует контракт [TokenFactory], координируя процессы
// валидации, сборки и криптографической подписи новых JWT-токенов
// как симметричными (HMAC), так и асимметричными (RSA, ECDSA, EdDSA) ключами.
type Factory struct {
	issuer             string
	audiences          []string
	signingMethod      jwt.SigningMethod
	signingKey         any // []byte для HMAC, *rsa.PrivateKey для RSA/RSAPSS, *ecdsa.PrivateKey для ECDSA и т.д.
	expirationInterval time.Duration
	idBuilder          TokenIDBuilderFunc
	audienceProvider   AudienceProviderFunc
}

var _ TokenFactory = (*Factory)(nil)

// NewFactory создает и инициализирует новый экземпляр [Factory] для сборки и подписи JWT-токенов.
//
// Параметр rawKey интерпретируется в зависимости от выбранного алгоритма signingMethodName:
//   - для HMAC (HS256, HS384, HS512) — сырой байтовый секрет;
//   - для RSA / RSA-PSS (RS256..RS512, PS256..PS512) — приватный ключ в формате PEM (PKCS#1 или PKCS#8);
//   - для ECDSA (ES256, ES384, ES512) — приватный ключ EC в формате PEM;
//   - для EdDSA — приватный ключ Ed25519 в формате PEM.
//
// Если idBuilder равен nil, используется встроенный генератор случайных UUID v4 с префиксом "undef-".
// Если audienceProvider равен nil, используется провайдер по умолчанию, возвращающий статический
// срез audiences, переданный при инициализации.
func NewFactory(
	issuer string,
	audiences []string,
	signingMethodName string,
	rawKey []byte,
	expirationInterval time.Duration,
	idBuilder TokenIDBuilderFunc,
	audienceProvider AudienceProviderFunc,
) (*Factory, error) {
	if strings.TrimSpace(issuer) == "" {
		return nil, errs.NewInvalidArgumentError("issuer", "is required")
	}
	if len(rawKey) == 0 {
		return nil, errs.NewInvalidArgumentError("rawKey", "is required")
	}
	if expirationInterval <= 0 {
		return nil, errs.NewInvalidArgumentError("expirationInterval", "must be greater than 0")
	}

	signingMethod, err := GetSigningMethod(signingMethodName)
	if err != nil {
		return nil, err
	}

	signingKey, err := resolveSigningKey(signingMethod, rawKey)
	if err != nil {
		return nil, errs.NewUtlJWTError("resolve signing key failed", err)
	}

	res := &Factory{
		issuer:             issuer,
		audiences:          slices.Clone(audiences),
		signingMethod:      signingMethod,
		signingKey:         signingKey,
		expirationInterval: expirationInterval,
		idBuilder:          idBuilder,
		audienceProvider:   audienceProvider,
	}

	if utils.IsNil(idBuilder) {
		res.idBuilder = res.defaultIDBuilder
	}
	if utils.IsNil(audienceProvider) {
		res.audienceProvider = res.defaultAudienceProvider
	}

	return res, nil
}

// Claims выполняет валидацию бизнес-инвариантов переданного билдера [SubjectClaimsBuilder],
// обогащает утверждения метаданными токена (iss, aud, jti, iat, exp, nbf) и возвращает
// укомплектованный объект [SubjectClaims].
func (f *Factory) Claims(builder *SubjectClaimsBuilder) (*SubjectClaims, error) {
	if utils.IsNil(builder) {
		return nil, errs.NewInvalidArgumentError("builder", "is required")
	}
	claimsID, err := f.idBuilder()
	if err != nil {
		return nil, errs.NewUtlJWTError("token id builder failed", err)
	}

	audiences, err := f.audienceProvider()
	if err != nil {
		return nil, errs.NewUtlJWTError("audience provider failed", err)
	}

	currentTime := time.Now().UTC()
	claims := builder.
		WithIssuer(f.issuer).
		WithAudience(audiences...).
		WithID(claimsID).
		WithIssuedAt(currentTime).
		WithExpiresAt(currentTime.Add(f.expirationInterval)).
		WithNotBefore(currentTime).
		Build()
	if err := claims.ValidateSubject(); err != nil {
		return nil, err
	}

	return claims, nil
}

// Token собирает неподписанный объект [jwt.Token] на основе подготовленных утверждений [SubjectClaims].
func (f *Factory) Token(claims *SubjectClaims) (*jwt.Token, error) {
	if utils.IsNil(claims) {
		return nil, errs.NewInvalidArgumentError("claims", "is required")
	}

	return jwt.NewWithClaims(f.signingMethod, claims), nil
}

// TokenString осуществляет криптографическую подпись токена настроенным ключом и возвращает
// финальную компактную строку JWT.
func (f *Factory) TokenString(token *jwt.Token) (string, error) {
	if utils.IsNil(token) {
		return "", errs.NewInvalidArgumentError("token", "is required")
	}

	res, err := token.SignedString(f.signingKey)
	if err != nil {
		return "", errs.NewUtlJWTError("token signing failed", err)
	}

	return res, nil
}

func (f *Factory) defaultIDBuilder() (string, error) {
	res, err := uuid.NewRandom()
	if err != nil {
		return "", errs.NewUtlJWTError("generate UUID failed", err)
	}

	return fmt.Sprintf("undef-%s", res.String()), nil
}

func (f *Factory) defaultAudienceProvider() ([]string, error) {
	return slices.Clone(f.audiences), nil
}
