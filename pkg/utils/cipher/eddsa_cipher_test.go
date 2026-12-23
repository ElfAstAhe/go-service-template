package cipher

import (
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEdDSACipher_EncryptDecryptAndSeparatePairs(t *testing.T) {
	pubA, privA, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)
	pubB, privB, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)

	// Публичный ключ от пары B (для Encrypt), приватный от пары A (для Decrypt).
	c, err := NewEdDSACipher(pubB, privA)
	require.NoError(t, err)

	plain := []byte("secret-sealed-box")
	ctForB, err := c.Encrypt(plain)
	require.NoError(t, err)
	assert.NotEqual(t, plain, ctForB)

	// Шифротекст для B не должен расшифровываться приватным ключом A.
	_, err = c.Decrypt(ctForB)
	require.Error(t, err)

	onlyB, err := NewEdDSACipher(nil, privB)
	require.NoError(t, err)
	gotB, err := onlyB.Decrypt(ctForB)
	require.NoError(t, err)
	assert.Equal(t, plain, gotB)

	onlyPubA, err := NewEdDSACipher(pubA, nil)
	require.NoError(t, err)
	ctForA, err := onlyPubA.Encrypt(plain)
	require.NoError(t, err)

	gotA, err := c.Decrypt(ctForA)
	require.NoError(t, err)
	assert.Equal(t, plain, gotA)
}

func TestEdDSACipher_ValidationAndErrors(t *testing.T) {
	_, err := NewEdDSACipher(nil, nil)
	require.Error(t, err)
	_, err = NewEdDSACipher(make(ed25519.PublicKey, 16), nil)
	require.Error(t, err)
	_, err = NewEdDSACipher(nil, make(ed25519.PrivateKey, 16))
	require.Error(t, err)

	var nilCipher *EdDSACipher
	_, err = nilCipher.Encrypt([]byte("data"))
	require.Error(t, err)
	_, err = nilCipher.Decrypt([]byte("data"))
	require.Error(t, err)

	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)

	encOnly, err := NewEdDSACipher(pub, nil)
	require.NoError(t, err)
	ct, err := encOnly.Encrypt([]byte("secret"))
	require.NoError(t, err)
	_, err = encOnly.Decrypt(ct)
	require.Error(t, err)

	decOnly, err := NewEdDSACipher(nil, priv)
	require.NoError(t, err)
	_, err = decOnly.Encrypt([]byte("secret"))
	require.Error(t, err)

	ct[0] ^= 0xff
	_, err = decOnly.Decrypt(ct)
	require.Error(t, err)
}

func TestEdDSACipher_ConcurrentEncryptDecrypt(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)

	c, err := NewEdDSACipher(pub, priv)
	require.NoError(t, err)

	var wg sync.WaitGroup
	for g := range 8 {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			for i := range 25 {
				plain := []byte(fmt.Sprintf("worker-%d-msg-%d", worker, i))
				ct, encErr := c.Encrypt(plain)
				if !assert.NoError(t, encErr) {
					return
				}
				got, decErr := c.Decrypt(ct)
				if !assert.NoError(t, decErr) {
					return
				}
				assert.Equal(t, plain, got)
			}
		}(g)
	}
	wg.Wait()
}
