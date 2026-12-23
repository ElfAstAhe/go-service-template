package helper

// KeyGenerator создаёт новую пару асимметричных ключей в памяти.
type KeyGenerator[Priv any, Pub any] interface {
	// Generate генерирует новую случайную пару ключей (privateKey, publicKey).
	Generate() (privateKey Priv, publicKey Pub, err error)
}

// KeyCodec сериализует и десериализует ключи пары (Priv, Pub) в байты.
// Конкретный формат представления (PEM, DER или сырые байты) задаётся реализацией.
type KeyCodec[Priv any, Pub any] interface {
	// MarshalPrivateKey кодирует приватный ключ в срез байтов.
	MarshalPrivateKey(privateKey Priv) ([]byte, error)

	// UnmarshalPrivateKey восстанавливает приватный ключ из среза байтов.
	UnmarshalPrivateKey(raw []byte) (Priv, error)

	// MarshalPublicKey кодирует публичный ключ в срез байтов.
	MarshalPublicKey(publicKey Pub) ([]byte, error)

	// UnmarshalPublicKey восстанавливает публичный ключ из среза байтов.
	UnmarshalPublicKey(raw []byte) (Pub, error)
}

// Keys объединяет генерацию и сериализацию пары ключей (Priv, Pub).
type Keys[Priv any, Pub any] interface {
	KeyGenerator[Priv, Pub]
	KeyCodec[Priv, Pub]
}
