package cipher

import (
	"crypto/rand"
	"crypto/rsa"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRSACipher_EncryptDecryptAndSingleKeyModes(t *testing.T) {
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	full, err := NewRSACipher(&priv.PublicKey, priv)
	require.NoError(t, err)

	plain := []byte("secret-payload")
	ct, err := full.Encrypt(plain)
	require.NoError(t, err)
	assert.NotEqual(t, plain, ct)

	got, err := full.Decrypt(ct)
	require.NoError(t, err)
	assert.Equal(t, plain, got)

	encOnly, err := NewRSACipher(&priv.PublicKey, nil)
	require.NoError(t, err)
	ct2, err := encOnly.Encrypt(plain)
	require.NoError(t, err)
	_, err = encOnly.Decrypt(ct2)
	require.Error(t, err)

	decOnly, err := NewRSACipher(nil, priv)
	require.NoError(t, err)
	_, err = decOnly.Encrypt(plain)
	require.Error(t, err)
	got2, err := decOnly.Decrypt(ct2)
	require.NoError(t, err)
	assert.Equal(t, plain, got2)
}

func TestRSACipher_ValidationAndErrors(t *testing.T) {
	_, err := NewRSACipher(nil, nil)
	require.Error(t, err)

	var nilCipher *RSACipher
	_, err = nilCipher.Encrypt([]byte("data"))
	require.Error(t, err)
	_, err = nilCipher.Decrypt([]byte("data"))
	require.Error(t, err)

	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	c, err := NewRSACipher(&priv.PublicKey, priv)
	require.NoError(t, err)

	// Лимит RSA-2048 OAEP + SHA-256: 256 - 2*32 - 2 = 190 байт.
	_, err = c.Encrypt(make([]byte, 191))
	require.Error(t, err)

	ct, err := c.Encrypt([]byte("secret"))
	require.NoError(t, err)
	ct[0] ^= 0xff
	_, err = c.Decrypt(ct)
	require.Error(t, err)
}
