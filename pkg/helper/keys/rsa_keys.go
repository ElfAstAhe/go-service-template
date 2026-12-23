package keys

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/helper"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// Допустимые размеры ключей RSA в битах.
const (
	RSAKey2048 = 2048
	RSAKey4096 = 4096
)

// RSAKeys сужает [helper.Keys] до указателей на ключи RSA.
type RSAKeys interface {
	helper.Keys[*rsa.PrivateKey, *rsa.PublicKey]
}

// RSAHelper реализует [RSAKeys] с кодированием PKCS#8 и PKIX в формате PEM.
type RSAHelper struct {
	bits int
}

var _ RSAKeys = (*RSAHelper)(nil)

// NewRSAHelper создаёт хелпер ключей RSA заданной длины (не менее [RSAKey2048] бит).
func NewRSAHelper(bits int) (*RSAHelper, error) {
	if bits < RSAKey2048 {
		return nil, errs.NewInvalidArgumentError("bits", "must be at least 2048")
	}

	return &RSAHelper{bits: bits}, nil
}

// Generate создаёт новую случайную пару ключей RSA.
func (rkh *RSAHelper) Generate() (*rsa.PrivateKey, *rsa.PublicKey, error) {
	if utils.IsNil(rkh) || rkh.bits < RSAKey2048 {
		return nil, nil, errs.NewUtlCipherError("rsa keys helper is not initialized", nil)
	}

	privateKey, err := rsa.GenerateKey(rand.Reader, rkh.bits)
	if err != nil {
		return nil, nil, errs.NewUtlCipherError("generate rsa private key failed", err)
	}

	return privateKey, &privateKey.PublicKey, nil
}

// MarshalPrivateKey кодирует приватный ключ RSA в PEM-блок PKCS#8 ("PRIVATE KEY").
func (rkh *RSAHelper) MarshalPrivateKey(privateKey *rsa.PrivateKey) ([]byte, error) {
	if utils.IsNil(privateKey) {
		return nil, errs.NewInvalidArgumentError("privateKey", "is required")
	}

	der, err := x509.MarshalPKCS8PrivateKey(privateKey)
	if err != nil {
		return nil, errs.NewUtlCipherError("marshal rsa private key failed", err)
	}
	defer clear(der)

	return pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}), nil
}

// UnmarshalPrivateKey извлекает *rsa.PrivateKey из PEM (PKCS#8 или PKCS#1).
func (rkh *RSAHelper) UnmarshalPrivateKey(raw []byte) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode(raw)
	if utils.IsNil(block) {
		return nil, errs.NewUtlCipherError("decode private key pem block failed", nil)
	}

	if key, err := x509.ParsePKCS8PrivateKey(block.Bytes); err == nil {
		rsaKey, ok := key.(*rsa.PrivateKey)
		if !ok {
			return nil, errs.NewUtlCipherError("invalid rsa private key type", nil)
		}
		return rsaKey, nil
	}

	rsaKey, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		return nil, errs.NewUtlCipherError("parse rsa private key failed", err)
	}

	return rsaKey, nil
}

// MarshalPublicKey кодирует публичный ключ RSA в PEM-блок PKIX ("PUBLIC KEY").
func (rkh *RSAHelper) MarshalPublicKey(publicKey *rsa.PublicKey) ([]byte, error) {
	if utils.IsNil(publicKey) {
		return nil, errs.NewInvalidArgumentError("publicKey", "is required")
	}

	der, err := x509.MarshalPKIXPublicKey(publicKey)
	if err != nil {
		return nil, errs.NewUtlCipherError("marshal rsa public key failed", err)
	}

	return pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}), nil
}

// UnmarshalPublicKey извлекает *rsa.PublicKey из PEM (PKIX или PKCS#1).
func (rkh *RSAHelper) UnmarshalPublicKey(raw []byte) (*rsa.PublicKey, error) {
	block, _ := pem.Decode(raw)
	if block == nil {
		return nil, errs.NewUtlCipherError("decode public key pem block failed", nil)
	}

	if key, err := x509.ParsePKIXPublicKey(block.Bytes); err == nil {
		rsaKey, ok := key.(*rsa.PublicKey)
		if !ok {
			return nil, errs.NewUtlCipherError("invalid rsa public key type", nil)
		}
		return rsaKey, nil
	}

	rsaKey, err := x509.ParsePKCS1PublicKey(block.Bytes)
	if err != nil {
		return nil, errs.NewUtlCipherError("parse rsa public key failed", err)
	}

	return rsaKey, nil
}
