package cipher

import (
	"encoding/base64"
	"errors"
	"testing"

	"github.com/ElfAstAhe/go-service-template/pkg/utils"
	"github.com/ElfAstAhe/go-service-template/pkg/utils/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBase64Encoder_AllConstructorsRoundTrip(t *testing.T) {
	cipherBytes := []byte{0xfb, 0xff, 0xfe, 0x01}

	cases := []struct {
		name string
		ctor func(utils.Cipher) (*Base64Encoder, error)
		enc  *base64.Encoding
	}{
		{name: "std", ctor: NewBase64StdEncoder, enc: base64.StdEncoding},
		{name: "std_compact", ctor: NewBase64StdCompactEncoder, enc: base64.RawStdEncoding},
		{name: "url", ctor: NewBase64URLEncoder, enc: base64.URLEncoding},
		{name: "url_compact", ctor: NewBase64URLCompactEncoder, enc: base64.RawURLEncoding},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mockCipher := mocks.NewMockCipher(t)
			mockCipher.EXPECT().Encrypt([]byte("secret")).Return(cipherBytes, nil).Once()
			mockCipher.EXPECT().Decrypt(cipherBytes).Return([]byte("secret"), nil).Once()

			be, err := tc.ctor(mockCipher)
			require.NoError(t, err)

			gotCT, err := be.Encrypt("secret")
			require.NoError(t, err)
			assert.Equal(t, tc.enc.EncodeToString(cipherBytes), gotCT)

			gotPT, err := be.Decrypt(gotCT)
			require.NoError(t, err)
			assert.Equal(t, "secret", gotPT)
		})
	}
}

func TestBase64Encoder_ErrorsAndNil(t *testing.T) {
	_, err := NewBase64StdEncoder(nil)
	require.Error(t, err)
	_, err = NewBase64StdCompactEncoder(nil)
	require.Error(t, err)
	_, err = NewBase64URLEncoder(nil)
	require.Error(t, err)
	_, err = NewBase64URLCompactEncoder(nil)
	require.Error(t, err)
	_, err = newBase64Encoder(mocks.NewMockCipher(t), nil)
	require.Error(t, err)

	var nilEncoder *Base64Encoder
	_, err = nilEncoder.Encrypt("secret")
	require.Error(t, err)
	_, err = nilEncoder.Decrypt("AAAA")
	require.Error(t, err)

	_, err = (&Base64Encoder{cipher: mocks.NewMockCipher(t)}).Encrypt("secret")
	require.Error(t, err)

	boom := errors.New("boom")
	mockCipher := mocks.NewMockCipher(t)
	mockCipher.EXPECT().Encrypt([]byte("in")).Return(nil, boom).Once()
	mockCipher.EXPECT().Decrypt([]byte{0xde, 0xad}).Return(nil, boom).Once()

	be, err := NewBase64URLCompactEncoder(mockCipher)
	require.NoError(t, err)

	_, err = be.Encrypt("in")
	require.ErrorIs(t, err, boom)

	_, err = be.Decrypt("3q0=")
	require.Error(t, err)

	_, err = be.Decrypt("3q0")
	require.ErrorIs(t, err, boom)
}
