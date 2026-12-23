package keys

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRSAHelper_GenerateAndPEMRoundTrip(t *testing.T) {
	helper, err := NewRSAHelper(RSAKey2048)
	require.NoError(t, err)

	priv, pub, err := helper.Generate()
	require.NoError(t, err)
	require.NotNil(t, priv)
	require.NotNil(t, pub)
	assert.Equal(t, RSAKey2048, priv.N.BitLen())

	privPEM, err := helper.MarshalPrivateKey(priv)
	require.NoError(t, err)
	privBlock, _ := pem.Decode(privPEM)
	require.NotNil(t, privBlock)
	assert.Equal(t, "PRIVATE KEY", privBlock.Type)

	gotPriv, err := helper.UnmarshalPrivateKey(privPEM)
	require.NoError(t, err)
	assert.True(t, priv.Equal(gotPriv))

	pubPEM, err := helper.MarshalPublicKey(pub)
	require.NoError(t, err)
	pubBlock, _ := pem.Decode(pubPEM)
	require.NotNil(t, pubBlock)
	assert.Equal(t, "PUBLIC KEY", pubBlock.Type)

	gotPub, err := helper.UnmarshalPublicKey(pubPEM)
	require.NoError(t, err)
	assert.True(t, pub.Equal(gotPub))
}

func TestRSAHelper_PKCS1FallbackAndWrongKeyType(t *testing.T) {
	h, err := NewRSAHelper(RSAKey2048)
	require.NoError(t, err)

	priv, pub, err := h.Generate()
	require.NoError(t, err)

	pkcs1PrivPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(priv),
	})
	gotPriv, err := h.UnmarshalPrivateKey(pkcs1PrivPEM)
	require.NoError(t, err)
	assert.True(t, priv.Equal(gotPriv))

	pkcs1PubPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PUBLIC KEY",
		Bytes: x509.MarshalPKCS1PublicKey(pub),
	})
	gotPub, err := h.UnmarshalPublicKey(pkcs1PubPEM)
	require.NoError(t, err)
	assert.True(t, pub.Equal(gotPub))

	edPub, edPriv, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)
	edPrivDER, err := x509.MarshalPKCS8PrivateKey(edPriv)
	require.NoError(t, err)
	edPrivPEM := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: edPrivDER})
	_, err = h.UnmarshalPrivateKey(edPrivPEM)
	require.Error(t, err)

	edPubDER, err := x509.MarshalPKIXPublicKey(edPub)
	require.NoError(t, err)
	edPubPEM := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: edPubDER})
	_, err = h.UnmarshalPublicKey(edPubPEM)
	require.Error(t, err)
}

func TestRSAHelper_ValidationAndErrors(t *testing.T) {
	_, err := NewRSAHelper(1024)
	require.Error(t, err)
	_, err = NewRSAHelper(0)
	require.Error(t, err)

	var nilHelper *RSAHelper
	_, _, err = nilHelper.Generate()
	require.Error(t, err)
	_, _, err = (&RSAHelper{}).Generate()
	require.Error(t, err)

	h, err := NewRSAHelper(RSAKey2048)
	require.NoError(t, err)

	_, err = h.MarshalPrivateKey(nil)
	require.Error(t, err)
	_, err = h.MarshalPublicKey(nil)
	require.Error(t, err)

	_, err = h.UnmarshalPrivateKey(nil)
	require.Error(t, err)
	_, err = h.UnmarshalPrivateKey([]byte("not-a-pem"))
	require.Error(t, err)
	_, err = h.UnmarshalPublicKey(nil)
	require.Error(t, err)
	_, err = h.UnmarshalPublicKey([]byte("not-a-pem"))
	require.Error(t, err)

	badPEM := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: []byte("corrupted-der")})
	_, err = h.UnmarshalPrivateKey(badPEM)
	require.Error(t, err)
	badPubPEM := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: []byte("corrupted-der")})
	_, err = h.UnmarshalPublicKey(badPubPEM)
	require.Error(t, err)
}
