package helper

import (
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// PrefixedCipher расширяет [utils.Cipher] проверкой наличия маркера шифрования в байтах.
type PrefixedCipher interface {
	utils.Cipher
	// IsEncrypted сообщает, начинается ли ciphertext с маркера зашифрованных данных.
	IsEncrypted(ciphertext []byte) bool
}

// PrefixedEncodedCipher расширяет [utils.EncodedCipher] проверкой наличия маркера шифрования в строке.
type PrefixedEncodedCipher interface {
	utils.EncodedCipher
	// IsEncrypted сообщает, начинается ли ciphertext с маркера зашифрованных данных.
	IsEncrypted(ciphertext string) bool
}
