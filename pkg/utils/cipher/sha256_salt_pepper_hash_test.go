package cipher

import (
	"crypto/sha256"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSaltedPepperedSHA256Hash_EncryptVerifyAndErrors(t *testing.T) {
	_, err := NewSaltedPepperedSHA256Hash(nil, []byte("pepper"))
	require.Error(t, err)
	_, err = NewSaltedPepperedSHA256Hash([]byte("salt"), nil)
	require.Error(t, err)

	salt := []byte("record-salt")
	pepper := []byte("service-pepper")
	h, err := NewSaltedPepperedSHA256Hash(salt, pepper)
	require.NoError(t, err)

	// Мутация исходных срезов после создания не должна влиять на внутренние копии.
	salt[0] ^= 0xff
	pepper[0] ^= 0xff

	plain := []byte("user@example.com")
	got, err := h.Encrypt(plain)
	require.NoError(t, err)
	assert.Len(t, got, sha256.Size)

	ok, err := h.Verify(plain, got)
	require.NoError(t, err)
	assert.True(t, ok)

	ok, err = h.Verify([]byte("other@example.com"), got)
	require.NoError(t, err)
	assert.False(t, ok)

	_, err = h.Decrypt(got)
	require.Error(t, err)

	var nilHash *SaltedPepperedSHA256Hash
	_, err = nilHash.Encrypt(plain)
	require.Error(t, err)
}
