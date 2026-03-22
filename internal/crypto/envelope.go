// Package crypto provides cryptographic utilities for FlexGateway,
// including envelope encryption for secrets at rest.
package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
)

// KEKProvider wraps and unwraps data encryption keys using a key encryption key.
// Production implementations would delegate to a KMS (AWS KMS, GCP KMS, etc).
type KEKProvider interface {
	WrapKey(dek []byte) ([]byte, error)
	UnwrapKey(wrapped []byte) ([]byte, error)
}

// EncryptedBlob holds envelope-encrypted data: a wrapped DEK plus the
// AES-256-GCM ciphertext and nonce. Serializable to JSON for storage.
type EncryptedBlob struct {
	WrappedDEK []byte `json:"wrapped_dek"`
	Nonce      []byte `json:"nonce"`
	Ciphertext []byte `json:"ciphertext"`
	KeyID      string `json:"key_id"`
}

// EnvelopeEncryptor performs envelope encryption using a KEKProvider.
type EnvelopeEncryptor struct {
	kekProvider KEKProvider
}

// NewEnvelopeEncryptor creates an encryptor backed by the given KEK provider.
func NewEnvelopeEncryptor(provider KEKProvider) *EnvelopeEncryptor {
	return &EnvelopeEncryptor{kekProvider: provider}
}

// Encrypt generates a random AES-256 DEK, encrypts plaintext with AES-256-GCM,
// and wraps the DEK with the KEK provider.
func (e *EnvelopeEncryptor) Encrypt(plaintext []byte) (*EncryptedBlob, error) {
	// Generate random 32-byte DEK.
	dek := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, dek); err != nil {
		return nil, fmt.Errorf("generating DEK: %w", err)
	}

	// Create AES-256-GCM cipher from DEK.
	block, err := aes.NewCipher(dek)
	if err != nil {
		return nil, fmt.Errorf("creating AES cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("creating GCM: %w", err)
	}

	// Generate random nonce.
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("generating nonce: %w", err)
	}

	// Encrypt plaintext.
	ciphertext := gcm.Seal(nil, nonce, plaintext, nil)

	// Wrap the DEK with the KEK provider.
	wrappedDEK, err := e.kekProvider.WrapKey(dek)
	if err != nil {
		return nil, fmt.Errorf("wrapping DEK: %w", err)
	}

	return &EncryptedBlob{
		WrappedDEK: wrappedDEK,
		Nonce:      nonce,
		Ciphertext: ciphertext,
		KeyID:      hex.EncodeToString(wrappedDEK[:8]),
	}, nil
}

// Decrypt unwraps the DEK and decrypts the ciphertext.
func (e *EnvelopeEncryptor) Decrypt(blob *EncryptedBlob) ([]byte, error) {
	// Unwrap the DEK.
	dek, err := e.kekProvider.UnwrapKey(blob.WrappedDEK)
	if err != nil {
		return nil, fmt.Errorf("unwrapping DEK: %w", err)
	}

	// Recreate AES-256-GCM cipher from DEK.
	block, err := aes.NewCipher(dek)
	if err != nil {
		return nil, fmt.Errorf("creating AES cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("creating GCM: %w", err)
	}

	// Decrypt.
	plaintext, err := gcm.Open(nil, blob.Nonce, blob.Ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("decrypting: %w", err)
	}

	return plaintext, nil
}

// LocalKEKProvider wraps/unwraps DEKs using a local AES-256-GCM key.
// Suitable for development and testing. Production should use a KMS provider.
type LocalKEKProvider struct {
	kek []byte
}

// NewLocalKEKProvider creates a provider using the given 32-byte key.
func NewLocalKEKProvider(kek []byte) *LocalKEKProvider {
	return &LocalKEKProvider{kek: kek}
}

// WrapKey encrypts the DEK using the KEK with AES-256-GCM.
// Requires a 32-byte KEK for AES-256.
func (p *LocalKEKProvider) WrapKey(dek []byte) ([]byte, error) {
	if len(p.kek) != 32 {
		return nil, fmt.Errorf("KEK must be exactly 32 bytes for AES-256, got %d", len(p.kek))
	}
	block, err := aes.NewCipher(p.kek)
	if err != nil {
		return nil, fmt.Errorf("creating KEK cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("creating KEK GCM: %w", err)
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("generating KEK nonce: %w", err)
	}

	// Prepend nonce to ciphertext for self-contained wrapped key.
	wrapped := gcm.Seal(nonce, nonce, dek, nil)
	return wrapped, nil
}

// UnwrapKey decrypts the wrapped DEK using the KEK.
// Requires a 32-byte KEK for AES-256.
func (p *LocalKEKProvider) UnwrapKey(wrapped []byte) ([]byte, error) {
	if len(p.kek) != 32 {
		return nil, fmt.Errorf("KEK must be exactly 32 bytes for AES-256, got %d", len(p.kek))
	}
	block, err := aes.NewCipher(p.kek)
	if err != nil {
		return nil, fmt.Errorf("creating KEK cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("creating KEK GCM: %w", err)
	}

	if len(wrapped) < gcm.NonceSize() {
		return nil, fmt.Errorf("wrapped key too short")
	}

	nonce := wrapped[:gcm.NonceSize()]
	ciphertext := wrapped[gcm.NonceSize():]

	dek, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("unwrapping DEK: %w", err)
	}

	return dek, nil
}
