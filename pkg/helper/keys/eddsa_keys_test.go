package keys

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEdDSAHelper_GenerateAndPEMRoundTrip(t *testing.T) {
	h := NewEdDSAHelper()

	priv, pub, err := h.Generate()
	require.NoError(t, err)
	assert.Len(t, priv, ed25519.PrivateKeySize)
	assert.Len(t, pub, ed25519.PublicKeySize)

	privPEM, err := h.MarshalPrivateKey(priv)
	require.NoError(t, err)
	privBlock, _ := pem.Decode(privPEM)
	require.NotNil(t, privBlock)
	assert.Equal(t, "PRIVATE KEY", privBlock.Type)

	gotPriv, err := h.UnmarshalPrivateKey(privPEM)
	require.NoError(t, err)
	assert.True(t, priv.Equal(gotPriv))

	pubPEM, err := h.MarshalPublicKey(pub)
	require.NoError(t, err)
	pubBlock, _ := pem.Decode(pubPEM)
	require.NotNil(t, pubBlock)
	assert.Equal(t, "PUBLIC KEY", pubBlock.Type)

	gotPub, err := h.UnmarshalPublicKey(pubPEM)
	require.NoError(t, err)
	assert.True(t, pub.Equal(gotPub))
}

func TestEdDSAHelper_ValidationAndWrongKeyType(t *testing.T) {
	h := NewEdDSAHelper()

	_, err := h.MarshalPrivateKey(nil)
	require.Error(t, err)
	_, err = h.MarshalPrivateKey(make(ed25519.PrivateKey, 16))
	require.Error(t, err)
	_, err = h.MarshalPublicKey(nil)
	require.Error(t, err)
	_, err = h.MarshalPublicKey(make(ed25519.PublicKey, 16))
	require.Error(t, err)

	_, err = h.UnmarshalPrivateKey(nil)
	require.Error(t, err)
	_, err = h.UnmarshalPrivateKey([]byte("not-a-pem"))
	require.Error(t, err)
	_, err = h.UnmarshalPublicKey(nil)
	require.Error(t, err)
	_, err = h.UnmarshalPublicKey([]byte("not-a-pem"))
	require.Error(t, err)

	badPrivPEM := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: []byte("corrupted-der")})
	_, err = h.UnmarshalPrivateKey(badPrivPEM)
	require.Error(t, err)
	badPubPEM := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: []byte("corrupted-der")})
	_, err = h.UnmarshalPublicKey(badPubPEM)
	require.Error(t, err)

	rsaKey, err := rsa.GenerateKey(rand.Reader, RSAKey2048)
	require.NoError(t, err)
	rsaPrivDER, err := x509.MarshalPKCS8PrivateKey(rsaKey)
	require.NoError(t, err)
	rsaPrivPEM := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: rsaPrivDER})
	_, err = h.UnmarshalPrivateKey(rsaPrivPEM)
	require.Error(t, err)

	rsaPubDER, err := x509.MarshalPKIXPublicKey(&rsaKey.PublicKey)
	require.NoError(t, err)
	rsaPubPEM := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: rsaPubDER})
	_, err = h.UnmarshalPublicKey(rsaPubPEM)
	require.Error(t, err)
}
