package cipher

import (
	"encoding/base64"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// Base64Encoder декорирует [utils.Cipher], кодируя шифротекст в Base64-строку.
// Вариант алфавита и наличие выравнивания "=" выбираются фабричным конструктором.
type Base64Encoder struct {
	cipher   utils.Cipher
	encoding *base64.Encoding
}

var _ utils.EncodedCipher = (*Base64Encoder)(nil)

func newBase64Encoder(cipher utils.Cipher, encoding *base64.Encoding) (*Base64Encoder, error) {
	if utils.IsNil(cipher) {
		return nil, errs.NewInvalidArgumentError("cipher", "is required")
	}
	if utils.IsNil(encoding) {
		return nil, errs.NewInvalidArgumentError("encoding", "is required")
	}

	return &Base64Encoder{
		cipher:   cipher,
		encoding: encoding,
	}, nil
}

// NewBase64StdEncoder создаёт [Base64Encoder] на базе [base64.StdEncoding]
// (алфавит с "+" и "/", с выравниванием "=" до кратности 4).
// Подходит для классического Base64 вне URL: полей JSON, БД, YAML и MIME.
func NewBase64StdEncoder(cipher utils.Cipher) (*Base64Encoder, error) {
	return newBase64Encoder(cipher, base64.StdEncoding)
}

// NewBase64StdCompactEncoder создаёт [Base64Encoder] на базе [base64.RawStdEncoding]
// (алфавит с "+" и "/", без хвостового выравнивания "=").
// Подходит для компактного Base64 вне URL, когда получатель не требует padding "=".
func NewBase64StdCompactEncoder(cipher utils.Cipher) (*Base64Encoder, error) {
	return newBase64Encoder(cipher, base64.RawStdEncoding)
}

// NewBase64URLEncoder создаёт [Base64Encoder] на базе [base64.URLEncoding]
// (URL-безопасный алфавит с "-" и "_", с выравниванием "=" до кратности 4).
// Подходит для передачи в URL и заголовках при интеграции с системами, требующими "=".
func NewBase64URLEncoder(cipher utils.Cipher) (*Base64Encoder, error) {
	return newBase64Encoder(cipher, base64.URLEncoding)
}

// NewBase64URLCompactEncoder создаёт [Base64Encoder] на базе [base64.RawURLEncoding]
// (URL-безопасный алфавит с "-" и "_", без хвостового выравнивания "=").
// Подходит для JWT, OAuth/PKCE, query-параметров и сегментов пути без URL-экранирования.
func NewBase64URLCompactEncoder(cipher utils.Cipher) (*Base64Encoder, error) {
	return newBase64Encoder(cipher, base64.RawURLEncoding)
}

// Encrypt шифрует UTF-8 байты plaintext и возвращает шифротекст в выбранной Base64-кодировке.
func (be *Base64Encoder) Encrypt(plaintext string) (string, error) {
	if utils.IsNil(be) || utils.IsNil(be.cipher) || utils.IsNil(be.encoding) {
		return "", errs.NewUtlCipherError("base64 encoder is not initialized", nil)
	}

	raw := []byte(plaintext)
	defer clear(raw)

	data, err := be.cipher.Encrypt(raw)
	if err != nil {
		return "", errs.NewUtlCipherError("encrypt failed", err)
	}

	return be.encoding.EncodeToString(data), nil
}

// Decrypt декодирует Base64-строку ciphertext, расшифровывает данные и возвращает исходный текст.
func (be *Base64Encoder) Decrypt(ciphertext string) (string, error) {
	if utils.IsNil(be) || utils.IsNil(be.cipher) || utils.IsNil(be.encoding) {
		return "", errs.NewUtlCipherError("base64 encoder is not initialized", nil)
	}

	data, err := be.encoding.DecodeString(ciphertext)
	if err != nil {
		return "", errs.NewUtlCipherError("decode failed", err)
	}

	res, err := be.cipher.Decrypt(data)
	if err != nil {
		return "", errs.NewUtlCipherError("decrypt failed", err)
	}
	defer clear(res)

	return string(res), nil
}
