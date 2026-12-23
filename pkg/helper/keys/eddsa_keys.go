package keys

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/helper"
)

// EdDSAKeys сужает [helper.Keys] до типов ключей Ed25519.
type EdDSAKeys interface {
	helper.Keys[ed25519.PrivateKey, ed25519.PublicKey]
}

// EdDSAHelper реализует [EdDSAKeys] с кодированием PKCS#8 и PKIX в формате PEM.
type EdDSAHelper struct{}

var _ EdDSAKeys = (*EdDSAHelper)(nil)

// NewEdDSAHelper создаёт хелпер ключей Ed25519.
func NewEdDSAHelper() *EdDSAHelper {
	return &EdDSAHelper{}
}

// Generate создаёт новую случайную пару ключей Ed25519.
func (ekh *EdDSAHelper) Generate() (ed25519.PrivateKey, ed25519.PublicKey, error) {
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, nil, errs.NewUtlCipherError("generate eddsa keys failed", err)
	}

	return privateKey, publicKey, nil
}

// MarshalPrivateKey кодирует приватный ключ Ed25519 в PEM-блок PKCS#8 ("PRIVATE KEY").
func (ekh *EdDSAHelper) MarshalPrivateKey(privateKey ed25519.PrivateKey) ([]byte, error) {
	if len(privateKey) != ed25519.PrivateKeySize {
		return nil, errs.NewInvalidArgumentError("privateKey", "invalid ed25519 private key length")
	}

	der, err := x509.MarshalPKCS8PrivateKey(privateKey)
	if err != nil {
		return nil, errs.NewUtlCipherError("marshal eddsa private key failed", err)
	}
	defer clear(der)

	return pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}), nil
}

// UnmarshalPrivateKey извлекает [ed25519.PrivateKey] из PEM-блока PKCS#8.
func (ekh *EdDSAHelper) UnmarshalPrivateKey(raw []byte) (ed25519.PrivateKey, error) {
	block, _ := pem.Decode(raw)
	if block == nil {
		return nil, errs.NewUtlCipherError("decode private key pem block failed", nil)
	}

	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, errs.NewUtlCipherError("parse eddsa private key failed", err)
	}

	edKey, ok := key.(ed25519.PrivateKey)
	if !ok {
		return nil, errs.NewUtlCipherError("invalid eddsa private key type", nil)
	}

	return edKey, nil
}

// MarshalPublicKey кодирует публичный ключ Ed25519 в PEM-блок PKIX ("PUBLIC KEY").
func (ekh *EdDSAHelper) MarshalPublicKey(publicKey ed25519.PublicKey) ([]byte, error) {
	if len(publicKey) != ed25519.PublicKeySize {
		return nil, errs.NewInvalidArgumentError("publicKey", "invalid ed25519 public key length")
	}

	der, err := x509.MarshalPKIXPublicKey(publicKey)
	if err != nil {
		return nil, errs.NewUtlCipherError("marshal eddsa public key failed", err)
	}

	return pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}), nil
}

// UnmarshalPublicKey извлекает [ed25519.PublicKey] из PEM-блока PKIX.
func (ekh *EdDSAHelper) UnmarshalPublicKey(raw []byte) (ed25519.PublicKey, error) {
	block, _ := pem.Decode(raw)
	if block == nil {
		return nil, errs.NewUtlCipherError("decode public key pem block failed", nil)
	}

	key, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, errs.NewUtlCipherError("parse eddsa public key failed", err)
	}

	edKey, ok := key.(ed25519.PublicKey)
	if !ok {
		return nil, errs.NewUtlCipherError("invalid eddsa public key type", nil)
	}

	return edKey, nil
}
