// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package token

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testSecret = "this-is-a-very-secure-secret-key-for-testing-purposes"

func newTestManager(t *testing.T) *Manager {
	t.Helper()
	m, err := NewManager(testSecret, 15*time.Minute)
	require.NoError(t, err)
	return m
}

// --- NewManager ---

func TestNewManager_RejectsShortSecret(t *testing.T) {
	_, err := NewManager("short", 15*time.Minute)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "at least")
}

func TestNewManager_AcceptsValidSecret(t *testing.T) {
	m, err := NewManager(strings.Repeat("x", MinSecretLength), 15*time.Minute)
	require.NoError(t, err)
	assert.NotNil(t, m)
}

func TestNewManager_ZeroTTL(t *testing.T) {
	m, err := NewManager(testSecret, 0)
	require.NoError(t, err)
	assert.NotNil(t, m)
}

// --- GenerateAccessToken ---

func TestGenerateAccessToken_ProducesValidJWT(t *testing.T) {
	m := newTestManager(t)
	token, err := m.GenerateAccessToken(uuid.New(), "user", true)
	require.NoError(t, err)
	// JWT has 3 dot-separated parts.
	parts := strings.Split(token, ".")
	assert.Len(t, parts, 3)
}

func TestGenerateAccessToken_ClaimsAreCorrect(t *testing.T) {
	m := newTestManager(t)
	userID := uuid.New()

	tokenStr, err := m.GenerateAccessToken(userID, "admin", false)
	require.NoError(t, err)

	claims, err := m.ValidateAccessToken(tokenStr)
	require.NoError(t, err)

	assert.Equal(t, userID, claims.UserID)
	assert.Equal(t, "admin", claims.Role)
	assert.False(t, claims.EmailVerified)
	assert.Equal(t, userID.String(), claims.Subject)
}

func TestGenerateAccessToken_ExpiryMatchesTTL(t *testing.T) {
	ttl := 30 * time.Minute
	m, err := NewManager(testSecret, ttl)
	require.NoError(t, err)

	before := time.Now()
	tokenStr, err := m.GenerateAccessToken(uuid.New(), "user", true)
	require.NoError(t, err)

	claims, err := m.ValidateAccessToken(tokenStr)
	require.NoError(t, err)

	expectedExpiry := before.Add(ttl)
	// Allow 2 seconds of clock drift.
	assert.WithinDuration(t, expectedExpiry, claims.ExpiresAt.Time, 2*time.Second)
}

func TestGenerateAccessToken_IssuerIsFlairCV(t *testing.T) {
	m := newTestManager(t)
	tokenStr, err := m.GenerateAccessToken(uuid.New(), "user", true)
	require.NoError(t, err)

	claims, err := m.ValidateAccessToken(tokenStr)
	require.NoError(t, err)
	assert.Equal(t, "flaircv", claims.Issuer)
}

// --- ValidateAccessToken ---

func TestValidateAccessToken_ValidToken(t *testing.T) {
	m := newTestManager(t)
	userID := uuid.New()

	tokenStr, err := m.GenerateAccessToken(userID, "user", true)
	require.NoError(t, err)

	claims, err := m.ValidateAccessToken(tokenStr)
	require.NoError(t, err)
	assert.Equal(t, userID, claims.UserID)
	assert.Equal(t, "user", claims.Role)
	assert.True(t, claims.EmailVerified)
}

func TestValidateAccessToken_ExpiredToken(t *testing.T) {
	m, err := NewManager(testSecret, 1*time.Millisecond)
	require.NoError(t, err)

	tokenStr, err := m.GenerateAccessToken(uuid.New(), "user", true)
	require.NoError(t, err)

	time.Sleep(10 * time.Millisecond)

	_, err = m.ValidateAccessToken(tokenStr)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "token")
}

func TestValidateAccessToken_WrongSecret(t *testing.T) {
	m1, err := NewManager(strings.Repeat("a", 32), 15*time.Minute)
	require.NoError(t, err)
	m2, err := NewManager(strings.Repeat("b", 32), 15*time.Minute)
	require.NoError(t, err)

	tokenStr, err := m1.GenerateAccessToken(uuid.New(), "user", true)
	require.NoError(t, err)

	_, err = m2.ValidateAccessToken(tokenStr)
	require.Error(t, err)
}

func TestValidateAccessToken_MalformedToken(t *testing.T) {
	m := newTestManager(t)
	_, err := m.ValidateAccessToken("not.a.valid.jwt")
	require.Error(t, err)
}

func TestValidateAccessToken_EmptyToken(t *testing.T) {
	m := newTestManager(t)
	_, err := m.ValidateAccessToken("")
	require.Error(t, err)
}

// --- GenerateRefreshToken ---

func TestGenerateRefreshToken_ReturnsUniqueTokens(t *testing.T) {
	raw1, _, err1 := GenerateRefreshToken()
	require.NoError(t, err1)
	raw2, _, err2 := GenerateRefreshToken()
	require.NoError(t, err2)
	assert.NotEqual(t, raw1, raw2)
}

func TestGenerateRefreshToken_RawTokenFormat(t *testing.T) {
	raw, _, err := GenerateRefreshToken()
	require.NoError(t, err)
	assert.Len(t, raw, 64) // 32 bytes hex-encoded
}

func TestGenerateRefreshToken_HashMatchesHashFunction(t *testing.T) {
	raw, hash, err := GenerateRefreshToken()
	require.NoError(t, err)
	assert.Equal(t, HashRefreshToken(raw), hash)
}

// --- HashRefreshToken ---

func TestHashRefreshToken_Deterministic(t *testing.T) {
	input := "some-refresh-token-value"
	h1 := HashRefreshToken(input)
	h2 := HashRefreshToken(input)
	assert.Equal(t, h1, h2)
}

func TestHashRefreshToken_DifferentInputsDifferentOutputs(t *testing.T) {
	h1 := HashRefreshToken("token-a")
	h2 := HashRefreshToken("token-b")
	assert.NotEqual(t, h1, h2)
}

func TestHashRefreshToken_OutputFormat(t *testing.T) {
	h := HashRefreshToken("test-token")
	assert.Len(t, h, 64) // SHA-256 produces 32 bytes = 64 hex chars
	// Verify it's valid hex (all lowercase).
	for _, c := range h {
		assert.True(t, (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f'), "expected hex character, got %c", c)
	}
}
