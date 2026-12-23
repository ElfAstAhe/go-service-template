package cipher

import (
	"strings"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/helper"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// PrefixedEncoder декорирует [utils.EncodedCipher], добавляя текстовый префикс к шифротексту.
type PrefixedEncoder struct {
	cipher utils.EncodedCipher
	prefix string
}

var _ helper.PrefixedEncodedCipher = (*PrefixedEncoder)(nil)

// NewPrefixedEncoder создаёт [PrefixedEncoder] с заданным prefix (при пустом используется [DefaultCipherPrefix]).
func NewPrefixedEncoder(cipher utils.EncodedCipher, prefix string) (*PrefixedEncoder, error) {
	if utils.IsNil(cipher) {
		return nil, errs.NewInvalidArgumentError("cipher", "is required")
	}
	if prefix == "" {
		prefix = DefaultCipherPrefix
	}

	return &PrefixedEncoder{
		cipher: cipher,
		prefix: prefix,
	}, nil
}

// Encrypt шифрует plaintext и дописывает префикс спереди (например, "cipher::<encoded>").
func (pe *PrefixedEncoder) Encrypt(plaintext string) (string, error) {
	if utils.IsNil(pe) || utils.IsNil(pe.cipher) || pe.prefix == "" {
		return "", errs.NewUtlCipherError("prefixed encoder is not initialized", nil)
	}

	ct, err := pe.cipher.Encrypt(plaintext)
	if err != nil {
		return "", errs.NewUtlCipherError("encrypt failed", err)
	}

	return pe.prefix + ct, nil
}

// Decrypt срезает префикс и расшифровывает хвост; без префикса возвращает строку как есть.
func (pe *PrefixedEncoder) Decrypt(ciphertext string) (string, error) {
	if utils.IsNil(pe) || utils.IsNil(pe.cipher) || pe.prefix == "" {
		return "", errs.NewUtlCipherError("prefixed encoder is not initialized", nil)
	}

	payload, ok := strings.CutPrefix(ciphertext, pe.prefix)
	if !ok {
		return ciphertext, nil
	}

	plain, err := pe.cipher.Decrypt(payload)
	if err != nil {
		return "", errs.NewUtlCipherError("decrypt failed", err)
	}

	return plain, nil
}

// IsEncrypted сообщает, начинается ли data с установленного префикса.
func (pe *PrefixedEncoder) IsEncrypted(data string) bool {
	if utils.IsNil(pe) || utils.IsNil(pe.cipher) || pe.prefix == "" {
		return false
	}

	return strings.HasPrefix(data, pe.prefix)
}
