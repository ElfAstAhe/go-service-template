package cipher

import (
	"crypto/sha256"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEncrypt_AllCases(t *testing.T) {
	// prepare
	inst := NewSHA256Hash()
	data := []byte("12345")
	expectedDataLen := 32
	// act
	t.Run("positive 1", func(t *testing.T) {
		// act
		actual, err := inst.Encrypt(data)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, expectedDataLen, len(actual))
	})
	// act
	t.Run("positive 2", func(t *testing.T) {
		// act
		actual1, err1 := inst.Encrypt(data)
		actual2, err2 := inst.Encrypt(data)
		// assert
		assert.NoError(t, err1)
		assert.NoError(t, err2)
		assert.Equal(t, actual1, actual2)
		assert.Equal(t, len(actual1), len(actual2))

	})
}

func TestSHA256Hash_EncryptDecryptAndVerify(t *testing.T) {
	h := NewSHA256Hash()
	plain := []byte("refresh-token-value")
	expected := sha256.Sum256(plain)

	got, err := h.Encrypt(plain)
	require.NoError(t, err)
	assert.Len(t, got, sha256.Size)
	assert.Equal(t, expected[:], got)

	ok, err := h.Verify(plain, expected[:])
	require.NoError(t, err)
	assert.True(t, ok)

	ok, err = h.Verify([]byte("wrong-token"), expected[:])
	require.NoError(t, err)
	assert.False(t, ok)

	_, err = h.Decrypt(got)
	require.Error(t, err)
}
