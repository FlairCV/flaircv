// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"io"

	"github.com/google/uuid"
)

// Encryptor provides AES-256-GCM encryption and decryption for PII fields.
// Each user gets a derived key from the master key + user_id, so compromising
// one user's data doesn't expose another's.
type Encryptor struct {
	masterKey []byte
}

// NewEncryptor creates a new encryptor with the given master key.
// The master key must be at least 32 bytes (256 bits).
// If it's longer, it will be hashed to 32 bytes.
func NewEncryptor(masterKey string) (*Encryptor, error) {
	if len(masterKey) < 16 {
		return nil, fmt.Errorf("master key must be at least 16 characters")
	}

	// Derive a consistent 32-byte key from the master key.
	hash := sha256.Sum256([]byte(masterKey))
	return &Encryptor{
		masterKey: hash[:],
	}, nil
}

// Encrypt encrypts plaintext using AES-256-GCM with a user-specific derived key.
// Returns the ciphertext (nonce prepended) or nil if the plaintext is empty.
func (e *Encryptor) Encrypt(plaintext string, userID uuid.UUID) ([]byte, error) {
	if plaintext == "" {
		return nil, nil
	}

	derivedKey := e.deriveUserKey(userID)

	block, err := aes.NewCipher(derivedKey)
	if err != nil {
		return nil, fmt.Errorf("creating cipher: %w", err)
	}

	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("creating GCM: %w", err)
	}

	// Generate a random nonce.
	nonce := make([]byte, aesGCM.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("generating nonce: %w", err)
	}

	// Encrypt and prepend the nonce.
	ciphertext := aesGCM.Seal(nonce, nonce, []byte(plaintext), nil)
	return ciphertext, nil
}

// Decrypt decrypts ciphertext using AES-256-GCM with a user-specific derived key.
// Returns the plaintext or an empty string if the ciphertext is nil/empty.
func (e *Encryptor) Decrypt(ciphertext []byte, userID uuid.UUID) (string, error) {
	if len(ciphertext) == 0 {
		return "", nil
	}

	derivedKey := e.deriveUserKey(userID)

	block, err := aes.NewCipher(derivedKey)
	if err != nil {
		return "", fmt.Errorf("creating cipher: %w", err)
	}

	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("creating GCM: %w", err)
	}

	nonceSize := aesGCM.NonceSize()
	if len(ciphertext) < nonceSize {
		return "", fmt.Errorf("ciphertext too short")
	}

	nonce, encryptedData := ciphertext[:nonceSize], ciphertext[nonceSize:]

	plaintext, err := aesGCM.Open(nil, nonce, encryptedData, nil)
	if err != nil {
		return "", fmt.Errorf("decrypting: %w", err)
	}

	return string(plaintext), nil
}

// deriveUserKey derives a user-specific AES-256 key from the master key and user ID.
// This ensures each user's PII is encrypted with a unique key.
func (e *Encryptor) deriveUserKey(userID uuid.UUID) []byte {
	// Combine master key + user_id bytes, then hash to get a 32-byte derived key.
	combined := make([]byte, 0, len(e.masterKey)+16)
	combined = append(combined, e.masterKey...)
	combined = append(combined, userID[:]...)
	hash := sha256.Sum256(combined)
	return hash[:]
}

// KeyID returns a stable identifier for the current master key.
// Used to store alongside encrypted data so we know which key was used.
func (e *Encryptor) KeyID() string {
	hash := sha256.Sum256(e.masterKey)
	return fmt.Sprintf("%x", hash[:8])
}
