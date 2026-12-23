package cipher

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

func TestBcryptHash_EncryptVerifyAndErrors(t *testing.T) {
	_, err := NewBcryptHash(bcrypt.MinCost - 1)
	require.Error(t, err)
	_, err = NewBcryptHash(bcrypt.MaxCost + 1)
	require.Error(t, err)

	h, err := NewBcryptHash(bcrypt.MinCost)
	require.NoError(t, err)

	plain := []byte("strong-user-password")
	hash1, err := h.Encrypt(plain)
	require.NoError(t, err)
	hash2, err := h.Encrypt(plain)
	require.NoError(t, err)
	assert.NotEqual(t, hash1, hash2)

	ok, err := h.Verify(plain, hash1)
	require.NoError(t, err)
	assert.True(t, ok)

	ok, err = h.Verify([]byte("wrong-password"), hash1)
	require.NoError(t, err)
	assert.False(t, ok)

	_, err = h.Encrypt(make([]byte, 73))
	require.Error(t, err)
	_, err = h.Decrypt(hash1)
	require.Error(t, err)
	_, err = h.Verify(plain, []byte("invalid-bcrypt"))
	require.Error(t, err)

	var nilHash *BcryptHash
	_, err = nilHash.Encrypt(plain)
	require.Error(t, err)
}
