package cipher

import (
	"bytes"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/helper"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// DefaultCipherPrefix задаёт маркер по умолчанию для зашифрованных значений.
const DefaultCipherPrefix string = "cipher::"

// PrefixedCipher декорирует [utils.Cipher], добавляя бинарный префикс к шифротексту.
type PrefixedCipher struct {
	cipher utils.Cipher
	prefix []byte
}

var _ helper.PrefixedCipher = (*PrefixedCipher)(nil)

// NewPrefixedCipher создаёт [PrefixedCipher] с копией prefix (при пустом используется [DefaultCipherPrefix]).
func NewPrefixedCipher(cipher utils.Cipher, prefix string) (*PrefixedCipher, error) {
	if utils.IsNil(cipher) {
		return nil, errs.NewInvalidArgumentError("cipher", "is required")
	}
	if prefix == "" {
		prefix = DefaultCipherPrefix
	}

	return &PrefixedCipher{
		cipher: cipher,
		prefix: []byte(prefix),
	}, nil
}

// Encrypt шифрует plaintext и добавляет префикс спереди.
func (pc *PrefixedCipher) Encrypt(data []byte) ([]byte, error) {
	if utils.IsNil(pc) || utils.IsNil(pc.cipher) || len(pc.prefix) == 0 {
		return nil, errs.NewUtlCipherError("prefixed cipher is not initialized", nil)
	}

	ct, err := pc.cipher.Encrypt(data)
	if err != nil {
		return nil, errs.NewUtlCipherError("encrypt failed", err)
	}

	out := make([]byte, 0, len(pc.prefix)+len(ct))
	out = append(out, pc.prefix...)

	return append(out, ct...), nil
}

// Decrypt срезает префикс и расшифровывает хвост; без префикса возвращает копию входа как есть.
func (pc *PrefixedCipher) Decrypt(cipheredData []byte) ([]byte, error) {
	if utils.IsNil(pc) || utils.IsNil(pc.cipher) || len(pc.prefix) == 0 {
		return nil, errs.NewUtlCipherError("prefixed cipher is not initialized", nil)
	}

	payload, ok := bytes.CutPrefix(cipheredData, pc.prefix)
	if !ok {
		return append([]byte(nil), cipheredData...), nil
	}

	plain, err := pc.cipher.Decrypt(payload)
	if err != nil {
		return nil, errs.NewUtlCipherError("decrypt failed", err)
	}

	return plain, nil
}

// IsEncrypted сообщает, начинается ли data с установленного префикса.
func (pc *PrefixedCipher) IsEncrypted(data []byte) bool {
	if utils.IsNil(pc) || len(pc.prefix) == 0 {
		return false
	}

	return bytes.HasPrefix(data, pc.prefix)
}
