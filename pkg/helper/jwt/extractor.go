package jwt

import (
	"fmt"
	"strings"
	"time"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
	"github.com/golang-jwt/jwt/v5"
)

// Extractor реализует контракт [TokenExtractor], разделяя криптографическую проверку подписи токена
// и валидацию стандартных и доменных утверждений [SubjectClaims].
type Extractor struct {
	claimsValidator *jwt.Validator
	tokenParseOpts  []jwt.ParserOption
	verifyKey       any // []byte для HMAC, *rsa.PublicKey для RSA/RSAPSS, *ecdsa.PublicKey для ECDSA и т.д.
}

var _ TokenExtractor = (*Extractor)(nil)

// NewExtractor создает и инициализирует новый экземпляр [Extractor] с заданными правилами
// проверки цифровой подписи и утверждений JWT.
//
// Параметр rawKey интерпретируется в зависимости от выбранного алгоритма signingMethodName:
//   - для HMAC (HS256, HS384, HS512) — сырой байтовый секрет (передаётся as-is);
//   - для RSA / RSA-PSS (RS256..RS512, PS256..PS512) — публичный (или приватный) ключ в формате PEM;
//   - для ECDSA (ES256, ES384, ES512) — публичный (или приватный) ключ EC в формате PEM;
//   - для EdDSA — публичный (или приватный) ключ Ed25519 в формате PEM.
func NewExtractor(
	rawKey []byte,
	signingMethodName string,
	audience string,
	issuer string,
	leeway time.Duration,
) (*Extractor, error) {
	if len(rawKey) == 0 {
		return nil, errs.NewInvalidArgumentError("rawKey", "is required")
	}

	signingMethod, err := GetSigningMethod(signingMethodName)
	if err != nil {
		return nil, err
	}

	verifyKey, err := resolveVerifyKey(signingMethod, rawKey)
	if err != nil {
		return nil, errs.NewUtlJWTError("resolve verify key failed", err)
	}

	// claims validator
	claimsValidator := jwt.NewValidator(
		jwt.WithAudience(audience),
		jwt.WithIssuer(issuer),
		jwt.WithIssuedAt(),
		jwt.WithNotBeforeRequired(),
		jwt.WithExpirationRequired(),
		jwt.WithLeeway(leeway),
	)
	// token parse options
	tokenParseOpts := []jwt.ParserOption{
		jwt.WithoutClaimsValidation(),
		jwt.WithValidMethods([]string{signingMethodName}),
	}

	return &Extractor{
		claimsValidator: claimsValidator,
		tokenParseOpts:  tokenParseOpts,
		verifyKey:       verifyKey,
	}, nil
}

// Claims извлекает утверждения [SubjectClaims] из токена и проверяет стандартные (aud, iss, exp, nbf, iat)
// и доменные (subject, subject_type, subject_id) инварианты.
func (e *Extractor) Claims(token *jwt.Token) (*SubjectClaims, error) {
	if utils.IsNil(token) {
		return nil, errs.NewInvalidArgumentError("token", "is required")
	}
	if utils.IsNil(token.Claims) {
		return nil, errs.NewUtlJWTError("token claims is required", nil)
	}

	claims, ok := token.Claims.(*SubjectClaims)
	if !ok {
		return nil, errs.NewUtlJWTError(fmt.Sprintf("unsupported token claims type [%s]", utils.GetFullTypeName(token.Claims)), nil)
	}
	if err := e.claimsValidator.Validate(claims); err != nil {
		return nil, errs.NewUtlJWTError("claims validation failed", err)
	}
	if err := claims.ValidateSubject(); err != nil {
		return nil, errs.NewUtlJWTError("claims subject validation failed", err)
	}

	return claims, nil
}

// Token парсит строку JWT и проверяет алгоритм и цифровую подпись без валидации утверждений.
// Для полной проверки сроков действия и полей субъекта полученный токен необходимо передать в [Extractor.Claims].
func (e *Extractor) Token(tokenStr string) (*jwt.Token, error) {
	if strings.TrimSpace(tokenStr) == "" {
		return nil, errs.NewInvalidArgumentError("token", "is required")
	}
	token, err := jwt.ParseWithClaims(tokenStr, newSubjectClaims(), func(_ *jwt.Token) (any, error) {
		return e.verifyKey, nil
	}, e.tokenParseOpts...)
	if err != nil {
		return nil, errs.NewUtlJWTError("token parse failed", err)
	}

	return token, nil
}
