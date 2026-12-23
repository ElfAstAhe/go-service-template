package cipher

import (
	"errors"
	"testing"

	"github.com/ElfAstAhe/go-service-template/pkg/utils/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPrefixedCipher_EncryptDecrypt(t *testing.T) {
	mockCipher := mocks.NewMockCipher(t)
	mockCipher.EXPECT().Encrypt([]byte("secret")).Return([]byte("ENC:secret"), nil).Once()
	mockCipher.EXPECT().Decrypt([]byte("ENC:secret")).Return([]byte("secret"), nil).Once()

	pc, err := NewPrefixedCipher(mockCipher, "")
	require.NoError(t, err)

	ct, err := pc.Encrypt([]byte("secret"))
	require.NoError(t, err)
	assert.Equal(t, []byte(DefaultCipherPrefix+"ENC:secret"), ct)
	assert.True(t, pc.IsEncrypted(ct))

	pt, err := pc.Decrypt(ct)
	require.NoError(t, err)
	assert.Equal(t, []byte("secret"), pt)

	raw := []byte("legacy-plain")
	ptLegacy, err := pc.Decrypt(raw)
	require.NoError(t, err)
	assert.Equal(t, raw, ptLegacy)
	ptLegacy[0] = 'X'
	assert.Equal(t, byte('l'), raw[0])
}

func TestPrefixedCipher_ErrorsAndNil(t *testing.T) {
	_, err := NewPrefixedCipher(nil, "")
	require.Error(t, err)

	boom := errors.New("boom")
	mockCipher := mocks.NewMockCipher(t)
	mockCipher.EXPECT().Encrypt([]byte("in")).Return(nil, boom).Once()
	mockCipher.EXPECT().Decrypt([]byte("bad")).Return(nil, boom).Once()

	pc, err := NewPrefixedCipher(mockCipher, "v1::")
	require.NoError(t, err)

	_, err = pc.Encrypt([]byte("in"))
	require.ErrorIs(t, err, boom)

	_, err = pc.Decrypt([]byte("v1::bad"))
	require.ErrorIs(t, err, boom)

	assert.True(t, pc.IsEncrypted([]byte("v1::bad")))
	assert.False(t, pc.IsEncrypted([]byte("v1:")))

	var nilPC *PrefixedCipher
	_, err = nilPC.Encrypt([]byte("in"))
	require.Error(t, err)
	_, err = nilPC.Decrypt([]byte("v1::bad"))
	require.Error(t, err)
	assert.False(t, nilPC.IsEncrypted([]byte("v1::bad")))
	assert.False(t, (&PrefixedCipher{}).IsEncrypted([]byte("any")))
}
