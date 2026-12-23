package cipher

import (
	"errors"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
	"golang.org/x/crypto/bcrypt"
)

// BcryptHash реализует односторонний адаптер [utils.Cipher] на базе bcrypt.
// Входной пароль ограничен 72 байтами; для проверки используйте Verify.
type BcryptHash struct {
	cost int
}

var _ utils.Cipher = (*BcryptHash)(nil)
var _ utils.CipherVerifier = (*BcryptHash)(nil)

// NewBcryptHash создаёт хэшер bcrypt с заданным cost (при 0 используется [bcrypt.DefaultCost]).
func NewBcryptHash(cost int) (*BcryptHash, error) {
	if cost == 0 {
		cost = bcrypt.DefaultCost
	}
	if cost < bcrypt.MinCost || cost > bcrypt.MaxCost {
		return nil, errs.NewInvalidArgumentError("cost", "out of bcrypt range")
	}
	return &BcryptHash{cost: cost}, nil
}

// Encrypt вычисляет bcrypt-хэш со встроенной случайной 16-байтной солью.
func (bh *BcryptHash) Encrypt(plaintext []byte) ([]byte, error) {
	if utils.IsNil(bh) || bh.cost < bcrypt.MinCost {
		return nil, errs.NewUtlCipherError("bcrypt hash is not initialized", nil)
	}
	sum, err := bcrypt.GenerateFromPassword(plaintext, bh.cost)
	if err != nil {
		return nil, errs.NewUtlCipherError("bcrypt generate failed", err)
	}
	return sum, nil
}

// Decrypt всегда возвращает ошибку, так как bcrypt — необратимая функция.
func (bh *BcryptHash) Decrypt(_ []byte) ([]byte, error) {
	return nil, errs.NewUtlCipherError("bcrypt is a one-way hash and cannot be decrypted", nil)
}

// Verify проверяет соответствие plaintext сохранённому bcrypt-хэшу encoded.
func (bh *BcryptHash) Verify(plaintext, encoded []byte) (bool, error) {
	err := bcrypt.CompareHashAndPassword(encoded, plaintext)
	if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		return false, nil
	}
	if err != nil {
		return false, errs.NewUtlCipherError("bcrypt compare failed", err)
	}
	return true, nil
}
