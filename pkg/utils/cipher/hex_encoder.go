package cipher

import (
	"encoding/hex"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// HexEncoder декорирует [utils.Cipher], кодируя шифротекст в Hex-строку.
type HexEncoder struct {
	cipher utils.Cipher
}

var _ utils.EncodedCipher = (*HexEncoder)(nil)

// NewHexEncoder создаёт экземпляр [HexEncoder] поверх переданного [utils.Cipher].
func NewHexEncoder(cipher utils.Cipher) (*HexEncoder, error) {
	if utils.IsNil(cipher) {
		return nil, errs.NewInvalidArgumentError("cipher", "is required")
	}

	return &HexEncoder{
		cipher: cipher,
	}, nil
}

// Encrypt шифрует UTF-8 байты plaintext и возвращает шифротекст в Hex-кодировке.
func (he *HexEncoder) Encrypt(plaintext string) (string, error) {
	if utils.IsNil(he) || utils.IsNil(he.cipher) {
		return "", errs.NewUtlCipherError("hex encoder is not initialized", nil)
	}

	raw := []byte(plaintext)
	defer clear(raw)

	data, err := he.cipher.Encrypt(raw)
	if err != nil {
		return "", errs.NewUtlCipherError("encrypt failed", err)
	}

	return hex.EncodeToString(data), nil
}

// Decrypt декодирует Hex-строку ciphertext, расшифровывает данные и возвращает исходный текст.
func (he *HexEncoder) Decrypt(ciphertext string) (string, error) {
	if utils.IsNil(he) || utils.IsNil(he.cipher) {
		return "", errs.NewUtlCipherError("hex encoder is not initialized", nil)
	}

	data, err := hex.DecodeString(ciphertext)
	if err != nil {
		return "", errs.NewUtlCipherError("decode failed", err)
	}

	res, err := he.cipher.Decrypt(data)
	if err != nil {
		return "", errs.NewUtlCipherError("decrypt failed", err)
	}
	defer clear(res)

	return string(res), nil
}
