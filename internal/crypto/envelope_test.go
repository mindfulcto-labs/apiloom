package crypto_test

import (
	"crypto/rand"
	"testing"

	"github.com/flexgateway/flexgateway/internal/crypto"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEnvelopeEncryptor_RoundTrip(t *testing.T) {
	kek := make([]byte, 32)
	_, err := rand.Read(kek)
	require.NoError(t, err)

	provider := crypto.NewLocalKEKProvider(kek)
	enc := crypto.NewEnvelopeEncryptor(provider)

	plaintext := []byte("secret API key: sk-1234567890abcdef")
	blob, err := enc.Encrypt(plaintext)
	require.NoError(t, err)
	require.NotNil(t, blob)

	decrypted, err := enc.Decrypt(blob)
	require.NoError(t, err)
	assert.Equal(t, plaintext, decrypted)
}

func TestEnvelopeEncryptor_DifferentPlaintextsProduceDifferentCiphertexts(t *testing.T) {
	kek := make([]byte, 32)
	_, err := rand.Read(kek)
	require.NoError(t, err)

	provider := crypto.NewLocalKEKProvider(kek)
	enc := crypto.NewEnvelopeEncryptor(provider)

	blob1, err := enc.Encrypt([]byte("secret one"))
	require.NoError(t, err)

	blob2, err := enc.Encrypt([]byte("secret two"))
	require.NoError(t, err)

	// Different ciphertexts due to random DEK + nonce
	assert.NotEqual(t, blob1.Ciphertext, blob2.Ciphertext)
	assert.NotEqual(t, blob1.WrappedDEK, blob2.WrappedDEK)
	assert.NotEqual(t, blob1.Nonce, blob2.Nonce)
}

func TestEnvelopeEncryptor_SamePlaintextProducesDifferentCiphertexts(t *testing.T) {
	kek := make([]byte, 32)
	_, err := rand.Read(kek)
	require.NoError(t, err)

	provider := crypto.NewLocalKEKProvider(kek)
	enc := crypto.NewEnvelopeEncryptor(provider)

	plaintext := []byte("same secret")
	blob1, err := enc.Encrypt(plaintext)
	require.NoError(t, err)

	blob2, err := enc.Encrypt(plaintext)
	require.NoError(t, err)

	// Random DEK + nonce means same plaintext produces different output
	assert.NotEqual(t, blob1.Ciphertext, blob2.Ciphertext)
}

func TestEnvelopeEncryptor_TamperedCiphertextFails(t *testing.T) {
	kek := make([]byte, 32)
	_, err := rand.Read(kek)
	require.NoError(t, err)

	provider := crypto.NewLocalKEKProvider(kek)
	enc := crypto.NewEnvelopeEncryptor(provider)

	blob, err := enc.Encrypt([]byte("sensitive data"))
	require.NoError(t, err)

	// Tamper with ciphertext
	blob.Ciphertext[0] ^= 0xFF

	_, err = enc.Decrypt(blob)
	assert.Error(t, err, "tampered ciphertext should fail GCM authentication")
}

func TestEnvelopeEncryptor_TamperedWrappedDEKFails(t *testing.T) {
	kek := make([]byte, 32)
	_, err := rand.Read(kek)
	require.NoError(t, err)

	provider := crypto.NewLocalKEKProvider(kek)
	enc := crypto.NewEnvelopeEncryptor(provider)

	blob, err := enc.Encrypt([]byte("sensitive data"))
	require.NoError(t, err)

	// Tamper with wrapped DEK
	blob.WrappedDEK[0] ^= 0xFF

	_, err = enc.Decrypt(blob)
	assert.Error(t, err, "tampered wrapped DEK should fail")
}

func TestEnvelopeEncryptor_KEKRotation(t *testing.T) {
	// Old KEK
	oldKEK := make([]byte, 32)
	_, err := rand.Read(oldKEK)
	require.NoError(t, err)

	oldProvider := crypto.NewLocalKEKProvider(oldKEK)
	encOld := crypto.NewEnvelopeEncryptor(oldProvider)

	// Encrypt with old KEK
	plaintext := []byte("data encrypted with old key")
	blob, err := encOld.Encrypt(plaintext)
	require.NoError(t, err)

	// New KEK
	newKEK := make([]byte, 32)
	_, err = rand.Read(newKEK)
	require.NoError(t, err)

	newProvider := crypto.NewLocalKEKProvider(newKEK)
	encNew := crypto.NewEnvelopeEncryptor(newProvider)

	// Cannot decrypt old blob with new KEK
	_, err = encNew.Decrypt(blob)
	assert.Error(t, err, "new KEK should not decrypt old blob")

	// Old KEK still decrypts old blob
	decrypted, err := encOld.Decrypt(blob)
	require.NoError(t, err)
	assert.Equal(t, plaintext, decrypted)

	// New KEK encrypts new data
	newPlaintext := []byte("data encrypted with new key")
	newBlob, err := encNew.Encrypt(newPlaintext)
	require.NoError(t, err)

	newDecrypted, err := encNew.Decrypt(newBlob)
	require.NoError(t, err)
	assert.Equal(t, newPlaintext, newDecrypted)
}

func TestEncryptedBlob_JSON(t *testing.T) {
	kek := make([]byte, 32)
	_, err := rand.Read(kek)
	require.NoError(t, err)

	provider := crypto.NewLocalKEKProvider(kek)
	enc := crypto.NewEnvelopeEncryptor(provider)

	plaintext := []byte("json serializable secret")
	blob, err := enc.Encrypt(plaintext)
	require.NoError(t, err)

	// Verify blob fields are non-empty
	assert.NotEmpty(t, blob.WrappedDEK)
	assert.NotEmpty(t, blob.Nonce)
	assert.NotEmpty(t, blob.Ciphertext)
	assert.NotEmpty(t, blob.KeyID)
}

func TestEnvelopeEncryptor_EmptyPlaintext(t *testing.T) {
	kek := make([]byte, 32)
	_, err := rand.Read(kek)
	require.NoError(t, err)

	provider := crypto.NewLocalKEKProvider(kek)
	enc := crypto.NewEnvelopeEncryptor(provider)

	blob, err := enc.Encrypt([]byte{})
	require.NoError(t, err)

	decrypted, err := enc.Decrypt(blob)
	require.NoError(t, err)
	assert.Empty(t, decrypted)
}

func TestLocalKEKProvider_InvalidKeySize(t *testing.T) {
	short := make([]byte, 16) // too short, need 32
	provider := crypto.NewLocalKEKProvider(short)
	enc := crypto.NewEnvelopeEncryptor(provider)

	_, err := enc.Encrypt([]byte("test"))
	assert.Error(t, err, "should reject non-32-byte KEK")
}
