// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package hash

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHashPassword_ReturnsValidBcryptHash(t *testing.T) {
	hashed, err := HashPassword("mysecurepassword")
	require.NoError(t, err)
	// bcrypt hashes start with $2a$ or $2b$ and include the cost.
	assert.True(t, strings.HasPrefix(hashed, "$2a$") || strings.HasPrefix(hashed, "$2b$"),
		"expected bcrypt hash prefix, got: %s", hashed[:4])
	assert.Contains(t, hashed, "$12$") // cost 12
}

func TestHashPassword_DifferentHashesForSameInput(t *testing.T) {
	h1, err := HashPassword("samepassword")
	require.NoError(t, err)
	h2, err := HashPassword("samepassword")
	require.NoError(t, err)
	assert.NotEqual(t, h1, h2, "bcrypt should produce different hashes due to random salt")
}

func TestCheckPassword_CorrectPassword(t *testing.T) {
	password := "correcthorsebatterystaple"
	hashed, err := HashPassword(password)
	require.NoError(t, err)
	err = CheckPassword(password, hashed)
	assert.NoError(t, err)
}

func TestCheckPassword_WrongPassword(t *testing.T) {
	hashed, err := HashPassword("correct")
	require.NoError(t, err)
	err = CheckPassword("wrong", hashed)
	assert.Error(t, err)
}

func TestCheckPassword_MalformedHash(t *testing.T) {
	err := CheckPassword("password", "not-a-bcrypt-hash")
	assert.Error(t, err)
}

func TestCheckPassword_EmptyPassword(t *testing.T) {
	hashed, err := HashPassword("realpassword")
	require.NoError(t, err)
	err = CheckPassword("", hashed)
	assert.Error(t, err)
}
