package cipher

import (
	"crypto/ed25519"
	"crypto/rand"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
	"github.com/teserakt-io/golang-ed25519/extra25519"
	"golang.org/x/crypto/nacl/box"
)

// EdDSACipher реализует [utils.Cipher] поверх ключей Ed25519, конвертируя их
// в Curve25519 для анонимного шифрования и проверки подлинности (Sealed Box).
// Допускает передачу ключей от разных пар: publicKey используется в Encrypt,
// а публичное плечо для Decrypt извлекается независимо из privateKey.
type EdDSACipher struct {
	hasPublic      bool
	hasPrivate     bool
	encPublicCurve [32]byte
	decPublicCurve [32]byte
	privateCurve   [32]byte
}

var _ utils.Cipher = (*EdDSACipher)(nil)

// NewEdDSACipher создаёт экземпляр [EdDSACipher]. Хотя бы один ключ должен быть задан.
func NewEdDSACipher(publicKey ed25519.PublicKey, privateKey ed25519.PrivateKey) (*EdDSACipher, error) {
	if len(publicKey) == 0 && len(privateKey) == 0 {
		return nil, errs.NewInvalidArgumentError("keys", "at least one Ed25519 key is required")
	}

	c := &EdDSACipher{}
	if len(publicKey) > 0 {
		if len(publicKey) != ed25519.PublicKeySize {
			return nil, errs.NewInvalidArgumentError("publicKey", "invalid Ed25519 public key length")
		}
		var pub [ed25519.PublicKeySize]byte
		copy(pub[:], publicKey)
		if !extra25519.PublicKeyToCurve25519(&c.encPublicCurve, &pub) {
			return nil, errs.NewUtlCipherError("convert public key to curve25519 failed", nil)
		}
		c.hasPublic = true
	}

	if len(privateKey) > 0 {
		if len(privateKey) != ed25519.PrivateKeySize {
			return nil, errs.NewInvalidArgumentError("privateKey", "invalid Ed25519 private key length")
		}
		var priv [ed25519.PrivateKeySize]byte
		var pub [ed25519.PublicKeySize]byte
		defer clear(priv[:])
		copy(priv[:], privateKey)
		copy(pub[:], privateKey[ed25519.SeedSize:])
		if !extra25519.PublicKeyToCurve25519(&c.decPublicCurve, &pub) {
			return nil, errs.NewUtlCipherError("convert private key public part to curve25519 failed", nil)
		}
		extra25519.PrivateKeyToCurve25519(&c.privateCurve, &priv)
		c.hasPrivate = true
	}

	return c, nil
}

// Encrypt шифрует plaintext в анонимный Sealed Box на публичном ключе Curve25519.
func (ec *EdDSACipher) Encrypt(plaintext []byte) ([]byte, error) {
	if utils.IsNil(ec) || !ec.hasPublic {
		return nil, errs.NewUtlCipherError("eddsa public key is not initialized", nil)
	}

	out, err := box.SealAnonymous(nil, plaintext, &ec.encPublicCurve, rand.Reader)
	if err != nil {
		return nil, errs.NewUtlCipherError("eddsa encrypt failed", err)
	}

	return out, nil
}

// Decrypt проверяет подлинность и расшифровывает Sealed Box на приватном ключе Curve25519.
func (ec *EdDSACipher) Decrypt(ciphertext []byte) ([]byte, error) {
	if utils.IsNil(ec) || !ec.hasPrivate {
		return nil, errs.NewUtlCipherError("eddsa private key is not initialized", nil)
	}

	plain, ok := box.OpenAnonymous(nil, ciphertext, &ec.decPublicCurve, &ec.privateCurve)
	if !ok {
		return nil, errs.NewUtlCipherError("eddsa decrypt / integrity check failed", nil)
	}

	return plain, nil
}
