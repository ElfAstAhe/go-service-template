package cipher

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"math"
	"strings"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
	"golang.org/x/crypto/argon2"
)

// Argon2idHash реализует односторонний адаптер [utils.Cipher] на базе Argon2id.
// Каждый вызов Encrypt генерирует новую 16-байтную соль; для проверки пароля используйте Verify.
type Argon2idHash struct {
	memory      uint32
	iterations  uint32
	parallelism uint8
	saltLen     uint32
	keyLen      uint32
}

var _ utils.Cipher = (*Argon2idHash)(nil)
var _ utils.CipherVerifier = (*Argon2idHash)(nil)

// NewArgon2idHash создаёт хэшер Argon2id с базовыми параметрами (64 MiB, 3 прохода, 2 потока).
func NewArgon2idHash() *Argon2idHash {
	return &Argon2idHash{memory: 64 * 1024, iterations: 3, parallelism: 2, saltLen: 16, keyLen: 32}
}

// Encrypt вычисляет хэш Argon2id со случайной солью и возвращает PHC-строку в байтах.
func (ah *Argon2idHash) Encrypt(plaintext []byte) ([]byte, error) {
	if utils.IsNil(ah) || ah.saltLen == 0 || ah.keyLen == 0 {
		return nil, errs.NewUtlCipherError("argon2id hash is not initialized", nil)
	}
	salt := make([]byte, ah.saltLen)
	if _, err := rand.Read(salt); err != nil {
		return nil, errs.NewUtlCipherError("fill random salt failed", err)
	}
	sum := argon2.IDKey(plaintext, salt, ah.iterations, ah.memory, ah.parallelism, ah.keyLen)
	defer clear(sum)
	phc := fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, ah.memory, ah.iterations, ah.parallelism,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(sum),
	)
	return []byte(phc), nil
}

// Decrypt всегда возвращает ошибку, так как Argon2id — необратимый KDF.
func (ah *Argon2idHash) Decrypt(_ []byte) ([]byte, error) {
	return nil, errs.NewUtlCipherError("argon2id is a one-way kdf and cannot be decrypted", nil)
}

// Verify сверяет plaintext с PHC-хэшем encoded в константное время.
func (ah *Argon2idHash) Verify(plaintext, encoded []byte) (bool, error) {
	parts := strings.Split(string(encoded), "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false, errs.NewUtlCipherError("invalid argon2id hash format", nil)
	}
	var version int
	var mem, iter uint32
	var par uint8
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return false, errs.NewUtlCipherError("unsupported argon2id version", err)
	}
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &mem, &iter, &par); err != nil {
		return false, errs.NewUtlCipherError("invalid argon2id params", err)
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false, errs.NewUtlCipherError("decode argon2id salt failed", err)
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false, errs.NewUtlCipherError("decode argon2id digest failed", err)
	}
	if len(want) == 0 || len(want) > math.MaxUint32 {
		return false, errs.NewUtlCipherError("invalid argon2id digest length", nil)
	}
	//nolint:gosec // G115: bounds checked above
	got := argon2.IDKey(plaintext, salt, iter, mem, par, uint32(len(want)))
	defer clear(got)

	return subtle.ConstantTimeCompare(got, want) == 1, nil
}
