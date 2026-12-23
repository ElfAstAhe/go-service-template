package cipher

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// RSACipher реализует [utils.Cipher] на базе RSA-OAEP с хэшем SHA-256.
// Допускает передачу только публичного ключа (режим шифрования)
// или только приватного ключа (режим дешифрования).
type RSACipher struct {
	publicKey  *rsa.PublicKey
	privateKey *rsa.PrivateKey
}

var _ utils.Cipher = (*RSACipher)(nil)

// NewRSACipher создаёт экземпляр [RSACipher]. Хотя бы один ключ должен быть задан.
func NewRSACipher(publicKey *rsa.PublicKey, privateKey *rsa.PrivateKey) (*RSACipher, error) {
	if utils.IsNil(publicKey) && utils.IsNil(privateKey) {
		return nil, errs.NewInvalidArgumentError("keys", "at least one RSA key is required")
	}

	return &RSACipher{
		publicKey:  publicKey,
		privateKey: privateKey,
	}, nil
}

// Encrypt шифрует plaintext по схеме RSA-OAEP (SHA-256) на публичном ключе.
func (rc *RSACipher) Encrypt(plaintext []byte) ([]byte, error) {
	if utils.IsNil(rc) || utils.IsNil(rc.publicKey) {
		return nil, errs.NewUtlCipherError("rsa public key is not initialized", nil)
	}

	res, err := rsa.EncryptOAEP(sha256.New(), rand.Reader, rc.publicKey, plaintext, nil)
	if err != nil {
		return nil, errs.NewUtlCipherError("rsa encrypt failed", err)
	}

	return res, nil
}

// Decrypt расшифровывает ciphertext по схеме RSA-OAEP (SHA-256) на приватном ключе.
func (rc *RSACipher) Decrypt(ciphertext []byte) ([]byte, error) {
	if utils.IsNil(rc) || utils.IsNil(rc.privateKey) {
		return nil, errs.NewUtlCipherError("rsa private key is not initialized", nil)
	}

	res, err := rsa.DecryptOAEP(sha256.New(), rand.Reader, rc.privateKey, ciphertext, nil)
	if err != nil {
		return nil, errs.NewUtlCipherError("rsa decrypt failed", err)
	}

	return res, nil
}
