package cipher

import (
	"errors"
	"testing"

	"github.com/ElfAstAhe/go-service-template/pkg/utils/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPrefixedEncoder_EncryptDecrypt(t *testing.T) {
	mockEncoder := mocks.NewMockEncodedCipher(t)
	mockEncoder.EXPECT().Encrypt("secret").Return("ENC:secret", nil).Once()
	mockEncoder.EXPECT().Decrypt("ENC:secret").Return("secret", nil).Once()

	pe, err := NewPrefixedEncoder(mockEncoder, "")
	require.NoError(t, err)

	ct, err := pe.Encrypt("secret")
	require.NoError(t, err)
	assert.Equal(t, DefaultCipherPrefix+"ENC:secret", ct)
	assert.True(t, pe.IsEncrypted(ct))

	pt, err := pe.Decrypt(ct)
	require.NoError(t, err)
	assert.Equal(t, "secret", pt)

	ptLegacy, err := pe.Decrypt("legacy-plain")
	require.NoError(t, err)
	assert.Equal(t, "legacy-plain", ptLegacy)
	assert.False(t, pe.IsEncrypted("legacy-plain"))
}

func TestPrefixedEncoder_ErrorsAndNil(t *testing.T) {
	_, err := NewPrefixedEncoder(nil, "")
	require.Error(t, err)

	boom := errors.New("boom")
	mockEncoder := mocks.NewMockEncodedCipher(t)
	mockEncoder.EXPECT().Encrypt("in").Return("", boom).Once()
	mockEncoder.EXPECT().Decrypt("bad").Return("", boom).Once()

	pe, err := NewPrefixedEncoder(mockEncoder, "v1::")
	require.NoError(t, err)

	_, err = pe.Encrypt("in")
	require.ErrorIs(t, err, boom)

	_, err = pe.Decrypt("v1::bad")
	require.ErrorIs(t, err, boom)

	assert.True(t, pe.IsEncrypted("v1::bad"))
	assert.False(t, pe.IsEncrypted("v1:"))

	var nilPE *PrefixedEncoder
	_, err = nilPE.Encrypt("in")
	require.Error(t, err)
	_, err = nilPE.Decrypt("v1::bad")
	require.Error(t, err)
	assert.False(t, nilPE.IsEncrypted("v1::bad"))
	assert.False(t, (&PrefixedEncoder{}).IsEncrypted("any"))
}
