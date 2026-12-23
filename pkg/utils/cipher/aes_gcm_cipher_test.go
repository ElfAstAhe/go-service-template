package cipher

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAesGcmCipher_EncryptDecryptAllKeySizes(t *testing.T) {
	sizes := []int{16, 24, 32}
	plain := []byte("secret-aes-gcm-payload")

	for _, size := range sizes {
		key := make([]byte, size)
		for i := range key {
			key[i] = byte(i + 1)
		}

		c, err := NewAesGcmCipher(key)
		require.NoError(t, err)

		ct1, err := c.Encrypt(plain)
		require.NoError(t, err)
		ct2, err := c.Encrypt(plain)
		require.NoError(t, err)

		assert.Len(t, ct1, 12+len(plain)+16)
		assert.NotEqual(t, ct1, ct2)

		got, err := c.Decrypt(ct1)
		require.NoError(t, err)
		assert.Equal(t, plain, got)
	}
}

func TestAesGcmCipher_ValidationAndTamper(t *testing.T) {
	_, err := NewAesGcmCipher(nil)
	require.Error(t, err)
	_, err = NewAesGcmCipher(make([]byte, 15))
	require.Error(t, err)

	var nilCipher *AesGcmCipher
	_, err = nilCipher.Encrypt([]byte("data"))
	require.Error(t, err)
	_, err = nilCipher.Decrypt([]byte("data"))
	require.Error(t, err)
	_, err = (&AesGcmCipher{}).Encrypt([]byte("data"))
	require.Error(t, err)

	key := make([]byte, 32)
	c, err := NewAesGcmCipher(key)
	require.NoError(t, err)

	// Меньше NonceSize (12) + Overhead (16) = 28 байт.
	_, err = c.Decrypt(make([]byte, 27))
	require.Error(t, err)

	ct, err := c.Encrypt([]byte("secret"))
	require.NoError(t, err)
	ct[len(ct)-1] ^= 0xff
	_, err = c.Decrypt(ct)
	require.Error(t, err)
}
