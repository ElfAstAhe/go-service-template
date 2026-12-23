package cipher

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestArgon2idHash_EncryptVerifyAndErrors(t *testing.T) {
	h := NewArgon2idHash()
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

	_, err = h.Decrypt(hash1)
	require.Error(t, err)

	_, err = h.Verify(plain, []byte("invalid-phc"))
	require.Error(t, err)

	var nilHash *Argon2idHash
	_, err = nilHash.Encrypt(plain)
	require.Error(t, err)
}
