// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package token

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// Claims holds the custom JWT claims for FlairCV access tokens.
//
// ActingAdminID is set only when the token was minted by an administrator
// acting on the user's behalf; it is empty for ordinary logins. It lives on the
// shared struct because the auth middleware must be able to read it from any
// token it validates, but only the enterprise build ever sets it.
type Claims struct {
	jwt.RegisteredClaims
	UserID        uuid.UUID `json:"user_id"`
	Role          string    `json:"role"`
	EmailVerified bool      `json:"email_verified"`

	ActingAdminID uuid.UUID `json:"acting_admin_id,omitempty"`
}

// Manager handles JWT access token generation and validation,
// as well as opaque refresh token generation.
type Manager struct {
	secret         []byte
	accessTokenTTL time.Duration
}

// MinSecretLength is the minimum length for the JWT HMAC secret.
// HS256 requires at least 256 bits (32 bytes) for adequate security.
const MinSecretLength = 32

// NewManager creates a new token manager with the given HMAC secret
// and access token time-to-live duration. Returns an error if the
// secret is shorter than MinSecretLength bytes.
func NewManager(secret string, accessTokenTTL time.Duration) (*Manager, error) {
	if len(secret) < MinSecretLength {
		return nil, fmt.Errorf("JWT secret must be at least %d characters (got %d)", MinSecretLength, len(secret))
	}
	return &Manager{
		secret:         []byte(secret),
		accessTokenTTL: accessTokenTTL,
	}, nil
}

// GenerateAccessToken creates a signed JWT access token for the given user.
func (m *Manager) GenerateAccessToken(userID uuid.UUID, role string, emailVerified bool) (string, error) {
	now := time.Now()
	claims := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(m.accessTokenTTL)),
			Issuer:    "flaircv",
		},
		UserID:        userID,
		Role:          role,
		EmailVerified: emailVerified,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(m.secret)
	if err != nil {
		return "", fmt.Errorf("signing access token: %w", err)
	}
	return signed, nil
}

// ValidateAccessToken parses and validates a JWT access token, returning the claims.
func (m *Manager) ValidateAccessToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return m.secret, nil
	})
	if err != nil {
		return nil, fmt.Errorf("parsing access token: %w", err)
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid access token claims")
	}

	return claims, nil
}

// GenerateRefreshToken creates a cryptographically random opaque refresh token.
// Returns the raw token (to send to the client) and the SHA-256 hash (to store in the DB).
func GenerateRefreshToken() (rawToken string, tokenHash string, err error) {
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return "", "", fmt.Errorf("generating random bytes: %w", err)
	}

	rawToken = hex.EncodeToString(tokenBytes)
	tokenHash = HashRefreshToken(rawToken)
	return rawToken, tokenHash, nil
}

// HashRefreshToken computes the SHA-256 hash of a raw refresh token for storage.
func HashRefreshToken(rawToken string) string {
	hash := sha256.Sum256([]byte(rawToken))
	return hex.EncodeToString(hash[:])
}
