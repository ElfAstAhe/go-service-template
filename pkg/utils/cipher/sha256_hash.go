package cipher

import (
	"crypto/sha256"
	"crypto/subtle"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// SHA256Hash реализует односторонний адаптер [utils.Cipher] на базе SHA-256.
//
// Структура не хранит состояния (stateless) и безопасна для конкурентного использования.
// Подходит для контрольных сумм и высокоэнтропийных секретов (например, случайных refresh-токенов).
// Не предназначен для хранения паролей (используйте argon2id или bcrypt) и низкоэнтропийных PII
// без секретного ключа (используйте HMAC-SHA256).
type SHA256Hash struct{}

var _ utils.Cipher = (*SHA256Hash)(nil)
var _ utils.CipherVerifier = (*SHA256Hash)(nil)

// NewSHA256Hash создаёт экземпляр хэшера SHA-256.
func NewSHA256Hash() *SHA256Hash {
	return &SHA256Hash{}
}

// Encrypt вычисляет дайджест SHA-256 длиной 32 байта (256 бит).
func (sh *SHA256Hash) Encrypt(plaintext []byte) ([]byte, error) {
	hash := sha256.Sum256(plaintext)
	return hash[:], nil
}

// Decrypt всегда возвращает ошибку, так как SHA-256 — необратимая односторонняя функция.
func (sh *SHA256Hash) Decrypt(_ []byte) ([]byte, error) {
	return nil, errs.NewUtlCipherError("sha256 is a one-way hash algorithm and cannot be decrypted", nil)
}

// Verify вычисляет дайджест от plaintext и сверяет его с expected за константное время.
func (sh *SHA256Hash) Verify(plaintext, expected []byte) (bool, error) {
	got, err := sh.Encrypt(plaintext)
	if err != nil {
		return false, err
	}

	return subtle.ConstantTimeCompare(got, expected) == 1, nil
}
