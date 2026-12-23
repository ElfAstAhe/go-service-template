package cipher

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/binary"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// SaltedPepperedSHA256Hash реализует односторонний адаптер [utils.Cipher]
// на базе HMAC-SHA256 с секретным перцем (ключ HMAC) и солью.
//
// Подходит для детерминированного индексирования и маскирования PII (email, телефон) в БД.
// Для пользовательских паролей всё равно следует использовать медленный KDF (argon2id или bcrypt).
type SaltedPepperedSHA256Hash struct {
	salt   []byte
	pepper []byte
}

var _ utils.Cipher = (*SaltedPepperedSHA256Hash)(nil)
var _ utils.CipherVerifier = (*SaltedPepperedSHA256Hash)(nil)

// NewSaltedPepperedSHA256Hash создаёт экземпляр хэшера с копиями salt и pepper.
func NewSaltedPepperedSHA256Hash(salt, pepper []byte) (*SaltedPepperedSHA256Hash, error) {
	if len(salt) == 0 {
		return nil, errs.NewInvalidArgumentError("salt", "must not be empty")
	}
	if len(pepper) == 0 {
		return nil, errs.NewInvalidArgumentError("pepper", "must not be empty")
	}

	return &SaltedPepperedSHA256Hash{
		salt:   append([]byte(nil), salt...),
		pepper: append([]byte(nil), pepper...),
	}, nil
}

// Encrypt вычисляет 32-байтный HMAC-SHA256(pepper, len(salt) || salt || plaintext).
func (sh *SaltedPepperedSHA256Hash) Encrypt(plaintext []byte) ([]byte, error) {
	if utils.IsNil(sh) || len(sh.salt) == 0 || len(sh.pepper) == 0 {
		return nil, errs.NewUtlCipherError("salted peppered sha256 hash is not initialized", nil)
	}

	mac := hmac.New(sha256.New, sh.pepper)
	var lenBuf [8]byte
	binary.BigEndian.PutUint64(lenBuf[:], uint64(len(sh.salt)))
	_, _ = mac.Write(lenBuf[:])
	_, _ = mac.Write(sh.salt)
	_, _ = mac.Write(plaintext)

	return mac.Sum(nil), nil
}

// Decrypt всегда возвращает ошибку, так как HMAC-SHA256 — необратимая односторонняя функция.
func (sh *SaltedPepperedSHA256Hash) Decrypt(_ []byte) ([]byte, error) {
	return nil, errs.NewUtlCipherError("hmac-sha256 is a one-way hash algorithm and cannot be decrypted", nil)
}

// Verify вычисляет дайджест от plaintext и сверяет его с expected за константное время.
func (sh *SaltedPepperedSHA256Hash) Verify(plaintext, expected []byte) (bool, error) {
	got, err := sh.Encrypt(plaintext)
	if err != nil {
		return false, err
	}

	return subtle.ConstantTimeCompare(got, expected) == 1, nil
}
