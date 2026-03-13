package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"io"

	"golang.org/x/crypto/argon2"
)

const (
	saltLen = 16
	keyLen  = 32 // AES-256
)

// Suite holds derived encryption and signing keys from a team passphrase.
type Suite struct {
	encKey  []byte // AES-256-GCM encryption key
	signKey []byte // HMAC-SHA256 signing key
}

// NewSuite derives encryption keys from a team passphrase.
// Uses argon2id for key derivation with a fixed salt derived from the passphrase itself.
// This ensures all team members with the same passphrase get the same keys.
func NewSuite(passphrase string) *Suite {
	// Use a deterministic salt so all team members derive the same keys.
	// The salt is a hash of the passphrase — not ideal for password storage,
	// but acceptable here since we need all peers to derive identical keys
	// without a key exchange protocol.
	saltHash := sha256.Sum256([]byte("lanchat-salt:" + passphrase))
	salt := saltHash[:saltLen]

	// Derive 64 bytes: first 32 for encryption, next 32 for signing
	derived := argon2.IDKey([]byte(passphrase), salt, 3, 64*1024, 4, 64)
	return &Suite{
		encKey:  derived[:32],
		signKey: derived[32:64],
	}
}

// Encrypt encrypts plaintext using AES-256-GCM.
func (s *Suite) Encrypt(plaintext []byte) ([]byte, error) {
	block, err := aes.NewCipher(s.encKey)
	if err != nil {
		return nil, fmt.Errorf("new cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("new gcm: %w", err)
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("gen nonce: %w", err)
	}
	return gcm.Seal(nonce, nonce, plaintext, nil), nil
}

// Decrypt decrypts ciphertext using AES-256-GCM.
func (s *Suite) Decrypt(ciphertext []byte) ([]byte, error) {
	block, err := aes.NewCipher(s.encKey)
	if err != nil {
		return nil, fmt.Errorf("new cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("new gcm: %w", err)
	}
	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, fmt.Errorf("ciphertext too short")
	}
	nonce, ct := ciphertext[:nonceSize], ciphertext[nonceSize:]
	return gcm.Open(nil, nonce, ct, nil)
}

// Sign creates an HMAC-SHA256 signature for data.
func (s *Suite) Sign(data []byte) []byte {
	mac := hmac.New(sha256.New, s.signKey)
	mac.Write(data)
	return mac.Sum(nil)
}

// Verify checks an HMAC-SHA256 signature.
func (s *Suite) Verify(data, signature []byte) bool {
	expected := s.Sign(data)
	return hmac.Equal(expected, signature)
}
