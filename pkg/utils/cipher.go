package utils

// Cipher описывает шифрование и дешифрование сырых байтов.
type Cipher interface {
	// Encrypt шифрует plaintext и возвращает сырой шифротекст.
	Encrypt(plaintext []byte) (ciphertext []byte, err error)

	// Decrypt проверяет целостность ciphertext (если поддерживается алгоритмом)
	// и возвращает исходные байты.
	Decrypt(ciphertext []byte) (plaintext []byte, err error)
}

// EncodedCipher оборачивает [Cipher], кодируя только шифротекст в печатную строку
// (Base64, Hex и т.п.). Открытый текст plaintext передаётся как обычная UTF-8 строка.
type EncodedCipher interface {
	// Encrypt шифрует UTF-8 байты plaintext и возвращает закодированный шифротекст.
	Encrypt(plaintext string) (ciphertext string, err error)

	// Decrypt декодирует ciphertext из текстового формата, расшифровывает его
	// и возвращает исходную UTF-8 строку.
	Decrypt(ciphertext string) (plaintext string, err error)
}

// CipherVerifier проверяет соответствие исходных данных plaintext ранее сохранённому дайджесту.
type CipherVerifier interface {
	Verify(plaintext, expected []byte) (bool, error)
}
