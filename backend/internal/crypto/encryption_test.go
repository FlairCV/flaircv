// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package crypto

import (
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testMasterKey = "my-very-secure-master-key-for-testing"

func newTestEncryptor(t *testing.T) *Encryptor {
	t.Helper()
	enc, err := NewEncryptor(testMasterKey)
	require.NoError(t, err)
	return enc
}

// --- NewEncryptor ---

func TestNewEncryptor_RejectsShortKey(t *testing.T) {
	_, err := NewEncryptor("short")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "at least 16")
}

func TestNewEncryptor_AcceptsValidKey(t *testing.T) {
	enc, err := NewEncryptor(strings.Repeat("k", 16))
	require.NoError(t, err)
	assert.NotNil(t, enc)
}

// --- Encrypt/Decrypt round-trip ---

func TestEncryptDecrypt_RoundTrip(t *testing.T) {
	enc := newTestEncryptor(t)
	userID := uuid.New()
	plaintext := "sensitive user data"

	ciphertext, err := enc.Encrypt(plaintext, userID)
	require.NoError(t, err)
	require.NotNil(t, ciphertext)

	decrypted, err := enc.Decrypt(ciphertext, userID)
	require.NoError(t, err)
	assert.Equal(t, plaintext, decrypted)
}

func TestEncryptDecrypt_EmptyPlaintext(t *testing.T) {
	enc := newTestEncryptor(t)
	userID := uuid.New()

	ciphertext, err := enc.Encrypt("", userID)
	assert.NoError(t, err)
	assert.Nil(t, ciphertext)

	decrypted, err := enc.Decrypt(nil, userID)
	assert.NoError(t, err)
	assert.Equal(t, "", decrypted)

	decrypted, err = enc.Decrypt([]byte{}, userID)
	assert.NoError(t, err)
	assert.Equal(t, "", decrypted)
}

func TestEncrypt_DifferentCiphertextEachTime(t *testing.T) {
	enc := newTestEncryptor(t)
	userID := uuid.New()
	plaintext := "same data"

	ct1, err := enc.Encrypt(plaintext, userID)
	require.NoError(t, err)
	ct2, err := enc.Encrypt(plaintext, userID)
	require.NoError(t, err)

	assert.NotEqual(t, ct1, ct2, "ciphertext should differ due to random nonce")
}

// --- Decrypt failure cases ---

func TestDecrypt_WrongUserID(t *testing.T) {
	enc := newTestEncryptor(t)
	userA := uuid.New()
	userB := uuid.New()

	ciphertext, err := enc.Encrypt("secret", userA)
	require.NoError(t, err)

	_, err = enc.Decrypt(ciphertext, userB)
	require.Error(t, err, "decrypting with wrong userID should fail (different derived key)")
}

func TestDecrypt_WrongMasterKey(t *testing.T) {
	enc1, err := NewEncryptor("master-key-alpha-1234567")
	require.NoError(t, err)
	enc2, err := NewEncryptor("master-key-bravo-1234567")
	require.NoError(t, err)

	userID := uuid.New()
	ciphertext, err := enc1.Encrypt("secret", userID)
	require.NoError(t, err)

	_, err = enc2.Decrypt(ciphertext, userID)
	require.Error(t, err)
}

func TestDecrypt_TruncatedCiphertext(t *testing.T) {
	enc := newTestEncryptor(t)
	_, err := enc.Decrypt([]byte{1, 2, 3}, uuid.New())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "too short")
}

func TestDecrypt_CorruptedCiphertext(t *testing.T) {
	enc := newTestEncryptor(t)
	userID := uuid.New()

	ciphertext, err := enc.Encrypt("important data", userID)
	require.NoError(t, err)

	// Flip the last byte.
	ciphertext[len(ciphertext)-1] ^= 0xFF

	_, err = enc.Decrypt(ciphertext, userID)
	require.Error(t, err)
}

// --- KeyID ---

func TestKeyID_Deterministic(t *testing.T) {
	enc := newTestEncryptor(t)
	assert.Equal(t, enc.KeyID(), enc.KeyID())
}

func TestKeyID_DifferentKeys(t *testing.T) {
	enc1, _ := NewEncryptor("master-key-one-1234567")
	enc2, _ := NewEncryptor("master-key-two-1234567")
	assert.NotEqual(t, enc1.KeyID(), enc2.KeyID())
}

func TestKeyID_Format(t *testing.T) {
	enc := newTestEncryptor(t)
	kid := enc.KeyID()
	assert.Len(t, kid, 16, "KeyID should be 16 hex chars (8 bytes)")
	for _, c := range kid {
		assert.True(t, (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f'), "expected hex char, got %c", c)
	}
}
