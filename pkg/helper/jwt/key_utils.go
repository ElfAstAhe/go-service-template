package jwt

import (
	"crypto"
	"fmt"
	"slices"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/golang-jwt/jwt/v5"
)

// resolveSigningKey преобразует сырой байтовый ключ в криптографический ключ нужного типа
// для подписи JWT-токенов в соответствии с выбранным алгоритмом [jwt.SigningMethod].
//
// Для HMAC ключ передаётся as-is (клонируется без модификации байтов).
// Для асимметричных алгоритмов ожидается приватный ключ в формате PEM.
func resolveSigningKey(method jwt.SigningMethod, rawKey []byte) (any, error) {
	template := "%s parse private key failed"
	var err error
	var res any
	switch method.(type) {
	case *jwt.SigningMethodHMAC:
		res, err = slices.Clone(rawKey), nil
	case *jwt.SigningMethodRSA, *jwt.SigningMethodRSAPSS:
		res, err = jwt.ParseRSAPrivateKeyFromPEM(rawKey)
	case *jwt.SigningMethodECDSA:
		res, err = jwt.ParseECPrivateKeyFromPEM(rawKey)
	case *jwt.SigningMethodEd25519:
		res, err = jwt.ParseEdPrivateKeyFromPEM(rawKey)
	default:
		res, err = nil, errs.NewUtlJWTError(fmt.Sprintf("unsupported signing method type %T", method), nil)
	}
	if err != nil {
		return nil, errs.NewUtlJWTError(fmt.Sprintf(template, method.Alg()), err)
	}

	return res, nil
}

// resolveVerifyKey преобразует сырой байтовый ключ в криптографический ключ нужного типа
// для проверки подписи JWT-токенов в соответствии с выбранным алгоритмом [jwt.SigningMethod].
//
// Для HMAC ключ передаётся as-is (клонируется без модификации байтов).
// Для асимметричных алгоритмов поддерживается как публичный PEM-ключ, так и приватный PEM-ключ
// (автоматически извлекается публичная часть — удобно для монолитных приложений и тестов).
func resolveVerifyKey(method jwt.SigningMethod, rawKey []byte) (any, error) {
	template := "%s parse public key failed"
	var err error
	var res any
	switch method.(type) {
	case *jwt.SigningMethodHMAC:
		res, err = slices.Clone(rawKey), nil
	case *jwt.SigningMethodRSA, *jwt.SigningMethodRSAPSS:
		res, err = parseRSAVerifyKey(rawKey)
	case *jwt.SigningMethodECDSA:
		res, err = parseECDSAVerifyKey(rawKey)
	case *jwt.SigningMethodEd25519:
		res, err = parseEd25519VerifyKey(rawKey)
	default:
		res, err = nil, errs.NewUtlJWTError(fmt.Sprintf("unsupported signing method type %T", method), nil)
	}
	if err != nil {
		return nil, errs.NewUtlJWTError(fmt.Sprintf(template, method.Alg()), err)
	}

	return res, nil
}

func parseRSAVerifyKey(rawKey []byte) (any, error) {
	pubKey, err := jwt.ParseRSAPublicKeyFromPEM(rawKey)
	if err == nil {
		return pubKey, nil
	}
	if privKey, privErr := jwt.ParseRSAPrivateKeyFromPEM(rawKey); privErr == nil {
		return privKey.Public(), nil
	}

	return nil, err
}

func parseECDSAVerifyKey(rawKey []byte) (any, error) {
	pubKey, err := jwt.ParseECPublicKeyFromPEM(rawKey)
	if err == nil {
		return pubKey, nil
	}
	if privKey, privErr := jwt.ParseECPrivateKeyFromPEM(rawKey); privErr == nil {
		return privKey.Public(), nil
	}

	return nil, err
}

func parseEd25519VerifyKey(rawKey []byte) (any, error) {
	pubKey, err := jwt.ParseEdPublicKeyFromPEM(rawKey)
	if err == nil {
		return pubKey, nil
	}
	if privKey, privErr := jwt.ParseEdPrivateKeyFromPEM(rawKey); privErr == nil {
		if signer, ok := privKey.(crypto.Signer); ok {
			return signer.Public(), nil
		}
	}

	return nil, err
}
