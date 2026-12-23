package cipher

import (
	"encoding/hex"
	"errors"
	"testing"

	"github.com/ElfAstAhe/go-service-template/pkg/utils/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHexEncoder_EncryptDecrypt(t *testing.T) {
	cipherBytes := []byte{0xde, 0xad, 0xbe, 0xef}
	hexCipher := hex.EncodeToString(cipherBytes)

	mockCipher := mocks.NewMockCipher(t)
	mockCipher.EXPECT().Encrypt([]byte("secret")).Return(cipherBytes, nil).Once()
	mockCipher.EXPECT().Decrypt(cipherBytes).Return([]byte("secret"), nil).Once()

	he, err := NewHexEncoder(mockCipher)
	require.NoError(t, err)

	gotCT, err := he.Encrypt("secret")
	require.NoError(t, err)
	assert.Equal(t, hexCipher, gotCT)

	gotPT, err := he.Decrypt(gotCT)
	require.NoError(t, err)
	assert.Equal(t, "secret", gotPT)
}

func TestHexEncoder_ErrorsAndNil(t *testing.T) {
	_, err := NewHexEncoder(nil)
	require.Error(t, err)

	var nilEncoder *HexEncoder
	_, err = nilEncoder.Encrypt("secret")
	require.Error(t, err)
	_, err = nilEncoder.Decrypt("deadbeef")
	require.Error(t, err)

	emptyEncoder := &HexEncoder{}
	_, err = emptyEncoder.Encrypt("secret")
	require.Error(t, err)
	_, err = emptyEncoder.Decrypt("deadbeef")
	require.Error(t, err)

	boom := errors.New("boom")
	mockCipher := mocks.NewMockCipher(t)
	mockCipher.EXPECT().Encrypt([]byte("in")).Return(nil, boom).Once()
	mockCipher.EXPECT().Decrypt([]byte{0xde, 0xad}).Return(nil, boom).Once()

	he, err := NewHexEncoder(mockCipher)
	require.NoError(t, err)

	_, err = he.Encrypt("in")
	require.ErrorIs(t, err, boom)

	_, err = he.Decrypt("not-hex-zzz")
	require.Error(t, err)

	_, err = he.Decrypt("dead")
	require.ErrorIs(t, err, boom)
}
