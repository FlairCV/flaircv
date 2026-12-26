// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package emailutil

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flaircv/flaircv/backend/internal/domain"
)

func TestValidateAndNormalize_ValidEmail(t *testing.T) {
	result, err := ValidateAndNormalize("user@example.com")
	require.NoError(t, err)
	assert.Equal(t, "user@example.com", result)
}

func TestValidateAndNormalize_UppercaseNormalized(t *testing.T) {
	result, err := ValidateAndNormalize("User@EXAMPLE.COM")
	require.NoError(t, err)
	assert.Equal(t, "user@example.com", result)
}

func TestValidateAndNormalize_WhitespaceTrimmed(t *testing.T) {
	result, err := ValidateAndNormalize("  user@example.com  ")
	require.NoError(t, err)
	assert.Equal(t, "user@example.com", result)
}

func TestValidateAndNormalize_EmptyString(t *testing.T) {
	_, err := ValidateAndNormalize("")
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrValidation))
}

func TestValidateAndNormalize_NoAtSign(t *testing.T) {
	_, err := ValidateAndNormalize("userexample.com")
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrValidation))
}

func TestValidateAndNormalize_EmptyLocalPart(t *testing.T) {
	_, err := ValidateAndNormalize("@example.com")
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrValidation))
}

func TestValidateAndNormalize_EmptyDomain(t *testing.T) {
	_, err := ValidateAndNormalize("user@")
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrValidation))
}

func TestValidateAndNormalize_PlusAddressingAllowed(t *testing.T) {
	result, err := ValidateAndNormalize("User+Tag@Example.com")
	require.NoError(t, err)
	assert.Equal(t, "user+tag@example.com", result)
}

func TestValidateAndNormalize_EmptyBaseBeforePlus(t *testing.T) {
	_, err := ValidateAndNormalize("+tag@example.com")
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrValidation))
}

func TestValidateAndNormalize_GmailOnlyDots(t *testing.T) {
	_, err := ValidateAndNormalize("...@gmail.com")
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrValidation))
}

func TestValidateAndNormalize_TwoAtSigns(t *testing.T) {
	_, err := ValidateAndNormalize("a@b@example.com")
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrValidation))
}

func TestCanonical(t *testing.T) {
	cases := []struct {
		name  string
		email string
		want  string
	}{
		{"plain", "user@example.com", "user@example.com"},
		{"lowercased and trimmed", "  User@Example.COM ", "user@example.com"},
		{"plus stripped on any domain", "user+tag@example.com", "user@example.com"},
		{"only first plus matters", "user+a+b@example.com", "user@example.com"},
		{"dots kept on non-gmail", "first.last@example.com", "first.last@example.com"},
		{"dots kept on workspace domain", "first.last@company.co", "first.last@company.co"},
		{"gmail dots removed", "test.mail@gmail.com", "testmail@gmail.com"},
		{"gmail dots and plus", "t.est.mail+2@gmail.com", "testmail@gmail.com"},
		{"googlemail mapped", "TestMail+1@googlemail.com", "testmail@gmail.com"},
		{"no at sign", "nope", "nope"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, Canonical(tc.email))
		})
	}
}

func TestCanonical_SameMailboxCollides(t *testing.T) {
	assert.Equal(t, Canonical("testmail+1@gmail.com"), Canonical("testmail+2@gmail.com"))
}

func TestCanonical_DifferentMailboxesDoNotCollide(t *testing.T) {
	assert.NotEqual(t, Canonical("testemail+1@gmail.com"), Canonical("testmailother+1@gmail.com"))
}

func TestValidateAndNormalize_MultipleDots(t *testing.T) {
	result, err := ValidateAndNormalize("user@sub.example.com")
	require.NoError(t, err)
	assert.Equal(t, "user@sub.example.com", result)
}

func TestValidateAndNormalize_OnlyWhitespace(t *testing.T) {
	_, err := ValidateAndNormalize("   ")
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrValidation))
}
