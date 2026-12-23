package cipher

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"io"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// AesGcmCipher реализует интерфейс [utils.Cipher], используя алгоритм симметричного
// блочного шифрования AES в режиме счётчика с аутентификацией Галуа (GCM - Galois/Counter Mode).
//
// Режим GCM является стандартом аутентифицированного шифрования (AEAD), обеспечивая
// конфиденциальность, подлинность и проверку целостности данных.
type AesGcmCipher struct {
	gcm cipher.AEAD
}

var _ utils.Cipher = (*AesGcmCipher)(nil)

// NewAesGcmCipher создаёт экземпляр [AesGcmCipher].
// Принимает секретный ключ длиной 16 байт (AES-128), 24 байта (AES-192) или 32 байта (AES-256).
func NewAesGcmCipher(key []byte) (*AesGcmCipher, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, errs.NewUtlCipherError("create cipher block failed", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, errs.NewUtlCipherError("create gcm mode failed", err)
	}

	return &AesGcmCipher{
		gcm: gcm,
	}, nil
}

// Encrypt шифрует plaintext со случайным Nonce и возвращает пакет формата
// [Nonce (12 байт)][Ciphertext][Tag (16 байт)].
func (a *AesGcmCipher) Encrypt(plaintext []byte) ([]byte, error) {
	if utils.IsNil(a) || utils.IsNil(a.gcm) {
		return nil, errs.NewUtlCipherError("aes gcm cipher is not initialized", nil)
	}

	nonce := make([]byte, a.gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, errs.NewUtlCipherError("fill random nonce failed", err)
	}

	return a.gcm.Seal(nonce, nonce, plaintext, nil), nil
}

// Decrypt проверяет длину и тег аутентификации ciphertext, извлекает Nonce
// и возвращает расшифрованные байты.
func (a *AesGcmCipher) Decrypt(ciphertext []byte) ([]byte, error) {
	if utils.IsNil(a) || utils.IsNil(a.gcm) {
		return nil, errs.NewUtlCipherError("aes gcm cipher is not initialized", nil)
	}

	nonceSize := a.gcm.NonceSize()
	if len(ciphertext) < nonceSize+a.gcm.Overhead() {
		return nil, errs.NewUtlCipherError("data validation failed", errs.NewInvalidArgumentError("ciphertext", "is too short"))
	}

	nonce, cipherData := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plain, err := a.gcm.Open(nil, nonce, cipherData, nil)
	if err != nil {
		return nil, errs.NewUtlCipherError("decrypt data / integrity check failed", err)
	}

	return plain, nil
}
