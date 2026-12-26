// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/flaircv/flaircv/backend/internal/audit"
	"github.com/flaircv/flaircv/backend/internal/config"
	"github.com/flaircv/flaircv/backend/internal/domain"
	emailpkg "github.com/flaircv/flaircv/backend/internal/email"
	"github.com/flaircv/flaircv/backend/internal/pkg/emailutil"
	"github.com/flaircv/flaircv/backend/internal/pkg/hash"
	"github.com/flaircv/flaircv/backend/internal/pkg/token"
	"github.com/flaircv/flaircv/backend/internal/ratelimit"
	"github.com/flaircv/flaircv/backend/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// rotateInput carries everything a refresh rotation needs. The edition-specific
// rotateSession implementations consume it (see auth_rotate_oss.go).
type rotateInput struct {
	UserID        pgtype.UUID
	UserUUID      uuid.UUID
	EmailVerified bool
	// PriorTokenID is the row being rotated out, so an implementation can
	// inspect properties of the session being replaced.
	PriorTokenID pgtype.UUID
	NewTokenHash string
}

// AuthResult holds the tokens and user summary returned after authentication.
type AuthResult struct {
	AccessToken     string
	RefreshToken    string
	UserID          uuid.UUID
	Email           string
	AiProvider      string
	CreditBalance   string
	StorageProvider string
	HasPassword     bool
	EmailVerified   bool
	CreatedAt       time.Time
}

// AuthService handles authentication business logic: register, login, refresh, logout.
// It coordinates between the repository and token manager. No HTTP-aware code.
type AuthService struct {
	pool             *pgxpool.Pool
	queries          *repository.Queries
	rateLimiter      ratelimit.RateLimiter
	tokenManager     *token.Manager
	refreshTokenTTL  time.Duration
	auditLogger      audit.Logger
	emailSender      emailpkg.Sender
	frontendURL      string
	sendWelcomeEmail bool
	// extConfig carries build-tagged settings (nil in tests). Only
	// edition-specific files read it; the OSS build has no fields to read.
	extConfig *config.ExtConfig
	// creditExpiryMonths returns how many months signup credits live for. It is
	// a function so a hot-reloaded config applies to the next registration.
	creditExpiryMonths func() int
}

// NewAuthService creates a new authentication service.
func NewAuthService(
	pool *pgxpool.Pool,
	queries *repository.Queries,
	rateLimiter ratelimit.RateLimiter,
	tokenManager *token.Manager,
	refreshTokenTTL time.Duration,
	auditLogger audit.Logger,
	emailSender emailpkg.Sender,
	frontendURL string,
	sendWelcomeEmail bool,
	extConfig *config.ExtConfig,
	creditExpiryMonths func() int,
) *AuthService {
	return &AuthService{
		pool:               pool,
		queries:            queries,
		rateLimiter:        rateLimiter,
		tokenManager:       tokenManager,
		refreshTokenTTL:    refreshTokenTTL,
		auditLogger:        auditLogger,
		emailSender:        emailSender,
		frontendURL:        frontendURL,
		sendWelcomeEmail:   sendWelcomeEmail,
		extConfig:          extConfig,
		creditExpiryMonths: creditExpiryMonths,
	}
}

// LoginOutcome is the result of a password login. Exactly one field is set:
// Session when a token pair was issued, Challenge when this edition requires
// the user to confirm the login with a code sent to their email first.
type LoginOutcome struct {
	Session   *AuthResult
	Challenge *LoginChallenge
}

// LoginChallenge is a pending two-step login awaiting the emailed code.
type LoginChallenge struct {
	// Token is the opaque, single-challenge token the client echoes back
	// together with the code. Only its hash is stored.
	Token     string
	ExpiresAt time.Time
}

// sessionUser is the subset of a users row needed to mint a session. Both
// lookup row types convert to it, so a single code path issues sessions
// whichever query found the user.
type sessionUser struct {
	ID              pgtype.UUID
	UUID            uuid.UUID
	Email           string
	AiProvider      string
	CreditBalance   pgtype.Numeric
	StorageProvider string
	HasPassword     bool
	IsActive        bool
	EmailVerified   bool
	CreatedAt       time.Time
}

func sessionUserFromEmailRow(u repository.GetUserByEmailRow) sessionUser {
	return sessionUser{
		ID:              u.ID,
		UUID:            uuidFromPgtype(u.ID),
		Email:           u.Email,
		AiProvider:      u.AiProvider,
		CreditBalance:   u.CreditBalance,
		StorageProvider: u.StorageProvider,
		HasPassword:     u.PasswordHash.Valid && u.PasswordHash.String != "",
		IsActive:        u.IsActive,
		EmailVerified:   u.EmailVerified,
		CreatedAt:       u.CreatedAt.Time,
	}
}

func sessionUserFromIDRow(u repository.GetUserByIDRow) sessionUser {
	return sessionUser{
		ID:              u.ID,
		UUID:            uuidFromPgtype(u.ID),
		Email:           u.Email,
		AiProvider:      u.AiProvider,
		CreditBalance:   u.CreditBalance,
		StorageProvider: u.StorageProvider,
		HasPassword:     u.PasswordHash.Valid && u.PasswordHash.String != "",
		IsActive:        u.IsActive,
		EmailVerified:   u.EmailVerified,
		CreatedAt:       u.CreatedAt.Time,
	}
}

// Login authenticates a user with email/password. What happens next is
// edition-specific (see finishLogin in auth_login_oss.go and
// auth_login_enterprise.go): the OSS build issues a session straight away,
// the enterprise build first emails a confirmation code.
func (s *AuthService) Login(ctx context.Context, email string, password string) (*LoginOutcome, error) {
	user, err := s.authenticatePassword(ctx, email, password)
	if err != nil {
		return nil, err
	}

	return s.finishLogin(ctx, user)
}

// authenticatePassword checks the credentials and returns the user without
// issuing anything. Failures are audited here so every caller feeds the same
// failed-login and suspicious-IP analytics.
func (s *AuthService) authenticatePassword(ctx context.Context, email string, password string) (sessionUser, error) {
	email = emailutil.Normalize(email)
	if email == "" || password == "" {
		return sessionUser{}, fmt.Errorf("%w: email and password are required", domain.ErrValidation)
	}

	user, err := s.queries.GetUserByEmail(ctx, email)
	if err != nil {
		if err == pgx.ErrNoRows {
			// Log this too: credential-stuffing lists are mostly emails that do
			// not exist here, so skipping it would hide the most common attack
			// shape from the failed-login and suspicious-IP analytics.
			_ = s.auditLogger.Log(ctx, audit.Event{
				ActorType:  "user",
				ActorID:    uuid.Nil,
				ActorEmail: email,
				EventType:  "auth",
				Action:     "auth.login_failed",
				Metadata: map[string]interface{}{
					"reason": "unknown_email",
				},
			})
			return sessionUser{}, fmt.Errorf("%w: invalid email or password", domain.ErrUnauthorized)
		}
		return sessionUser{}, fmt.Errorf("looking up user: %w", err)
	}

	// Check the account is active.
	if !user.IsActive {
		return sessionUser{}, fmt.Errorf("%w: account is deactivated", domain.ErrUnauthorized)
	}

	// OAuth-only accounts cannot log in with password.
	if !user.PasswordHash.Valid || user.PasswordHash.String == "" {
		return sessionUser{}, fmt.Errorf("%w: this account uses social login", domain.ErrUnauthorized)
	}

	// Verify password.
	if err := hash.CheckPassword(password, user.PasswordHash.String); err != nil {
		_ = s.auditLogger.Log(ctx, audit.Event{
			ActorType:    "user",
			ActorID:      uuidFromPgtype(user.ID),
			ActorEmail:   email,
			EventType:    "auth",
			Action:       "auth.login_failed",
			ResourceType: "user",
			ResourceID:   uuidFromPgtype(user.ID),
			Metadata: map[string]interface{}{
				"reason": "invalid_password",
			},
		})
		return sessionUser{}, fmt.Errorf("%w: invalid email or password", domain.ErrUnauthorized)
	}

	return sessionUserFromEmailRow(user), nil
}

// issueSession mints the token pair for an authenticated user and stores the
// refresh token through qtx, so a caller can run it inside its own
// transaction. It does not audit: the caller logs auth.login once its
// transaction has committed (see auditLogin).
func (s *AuthService) issueSession(ctx context.Context, qtx *repository.Queries, user sessionUser) (*AuthResult, error) {
	accessToken, err := s.tokenManager.GenerateAccessToken(user.UUID, "user", user.EmailVerified)
	if err != nil {
		return nil, fmt.Errorf("generating access token: %w", err)
	}

	rawRefreshToken, refreshTokenHash, err := token.GenerateRefreshToken()
	if err != nil {
		return nil, fmt.Errorf("generating refresh token: %w", err)
	}

	_, err = qtx.CreateRefreshToken(ctx, repository.CreateRefreshTokenParams{
		UserID:    user.ID,
		TokenHash: refreshTokenHash,
		ExpiresAt: pgtype.Timestamptz{Time: time.Now().Add(s.refreshTokenTTL), Valid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("storing refresh token: %w", err)
	}

	// Update last login timestamp (best-effort).
	_ = qtx.UpdateLastLoginAt(ctx, user.ID)

	return &AuthResult{
		AccessToken:     accessToken,
		RefreshToken:    rawRefreshToken,
		UserID:          user.UUID,
		Email:           user.Email,
		AiProvider:      user.AiProvider,
		CreditBalance:   numericToString(user.CreditBalance),
		StorageProvider: user.StorageProvider,
		HasPassword:     user.HasPassword,
		EmailVerified:   user.EmailVerified,
		CreatedAt:       user.CreatedAt,
	}, nil
}

// auditLogin records a completed login. metadata may be nil.
func (s *AuthService) auditLogin(ctx context.Context, user sessionUser, metadata map[string]interface{}) {
	slog.Info("user logged in",
		slog.String("user_id", user.UUID.String()),
	)

	_ = s.auditLogger.Log(ctx, audit.Event{
		ActorType:    "user",
		ActorID:      user.UUID,
		ActorEmail:   user.Email,
		EventType:    "auth",
		Action:       "auth.login",
		ResourceType: "user",
		ResourceID:   user.UUID,
		Metadata:     metadata,
	})
}

// RefreshToken validates a refresh token, rotates it, and returns a new token pair.
func (s *AuthService) RefreshToken(ctx context.Context, rawRefreshToken string) (*AuthResult, error) {
	if rawRefreshToken == "" {
		return nil, fmt.Errorf("%w: refresh token is required", domain.ErrValidation)
	}

	tokenHash := token.HashRefreshToken(rawRefreshToken)

	// Look up the refresh token.
	storedToken, err := s.queries.GetRefreshTokenByHash(ctx, tokenHash)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: invalid or expired refresh token", domain.ErrUnauthorized)
		}
		return nil, fmt.Errorf("looking up refresh token: %w", err)
	}

	// Check expiry.
	if time.Now().After(storedToken.ExpiresAt.Time) {
		return nil, fmt.Errorf("%w: refresh token has expired", domain.ErrUnauthorized)
	}

	// Begin transaction for token rotation.
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("beginning transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	qtx := s.queries.WithTx(tx)

	// Revoke the old refresh token (rotation).
	if err := qtx.RevokeRefreshToken(ctx, storedToken.ID); err != nil {
		return nil, fmt.Errorf("revoking old refresh token: %w", err)
	}

	// Look up the user to include in response.
	user, err := qtx.GetUserByID(ctx, storedToken.UserID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: user not found", domain.ErrUnauthorized)
		}
		return nil, fmt.Errorf("looking up user: %w", err)
	}

	if !user.IsActive {
		return nil, fmt.Errorf("%w: account is deactivated", domain.ErrUnauthorized)
	}

	// Generate new token pair.
	userUUID := uuidFromPgtype(user.ID)

	newRawRefreshToken, newRefreshTokenHash, err := token.GenerateRefreshToken()
	if err != nil {
		return nil, fmt.Errorf("generating refresh token: %w", err)
	}

	// Rotation is delegated so the enterprise build can preserve properties of
	// special sessions that the OSS build has no concept of. The OSS
	// implementation simply issues a standard user token pair.
	accessToken, err := s.rotateSession(ctx, qtx, rotateInput{
		UserID:        user.ID,
		UserUUID:      userUUID,
		EmailVerified: user.EmailVerified,
		PriorTokenID:  storedToken.ID,
		NewTokenHash:  newRefreshTokenHash,
	})
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("committing transaction: %w", err)
	}

	return &AuthResult{
		AccessToken:   accessToken,
		RefreshToken:  newRawRefreshToken,
		UserID:        userUUID,
		Email:         user.Email,
		AiProvider:    user.AiProvider,
		CreditBalance: numericToString(user.CreditBalance),
		EmailVerified: user.EmailVerified,
		CreatedAt:     user.CreatedAt.Time,
	}, nil
}

// Logout revokes the given refresh token. The caller is authenticated via JWT middleware.
func (s *AuthService) Logout(ctx context.Context, rawRefreshToken string) error {
	if rawRefreshToken == "" {
		return fmt.Errorf("%w: refresh token is required", domain.ErrValidation)
	}

	tokenHash := token.HashRefreshToken(rawRefreshToken)

	storedToken, err := s.queries.GetRefreshTokenByHash(ctx, tokenHash)
	if err != nil {
		if err == pgx.ErrNoRows {
			// Token already revoked or doesn't exist — treat as success.
			return nil
		}
		return fmt.Errorf("looking up refresh token: %w", err)
	}

	if err := s.queries.RevokeRefreshToken(ctx, storedToken.ID); err != nil {
		return fmt.Errorf("revoking refresh token: %w", err)
	}

	userUUID := uuidFromPgtype(storedToken.UserID)

	// Best-effort email lookup for audit.
	var actorEmail string
	if u, err := s.queries.GetUserByID(ctx, storedToken.UserID); err == nil {
		actorEmail = u.Email
	}

	slog.Info("user logged out",
		slog.String("user_id", userUUID.String()),
	)

	_ = s.auditLogger.Log(ctx, audit.Event{
		ActorType:    "user",
		ActorID:      userUUID,
		ActorEmail:   actorEmail,
		EventType:    "auth",
		Action:       "auth.logout",
		ResourceType: "user",
		ResourceID:   userUUID,
	})

	return nil
}

// isDuplicateKeyError checks if the error is a PostgreSQL unique constraint violation.
func isDuplicateKeyError(err error) bool {
	// pgx v5 uses pgconn.PgError. SQLSTATE 23505 = unique_violation.
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23505"
	}
	return false
}

// uuidFromPgtype converts pgtype.UUID to google/uuid.UUID.
func uuidFromPgtype(pgUUID pgtype.UUID) uuid.UUID {
	if !pgUUID.Valid {
		return uuid.Nil
	}
	return uuid.UUID(pgUUID.Bytes)
}

// numericToString converts a pgtype.Numeric to a string representation for JSON.
func numericToString(n pgtype.Numeric) string {
	if !n.Valid {
		return "0.0000"
	}
	// Use the pgtype text encoding.
	buf, err := n.MarshalJSON()
	if err != nil {
		return "0.0000"
	}
	// MarshalJSON wraps in quotes for JSON number; strip them.
	s := string(buf)
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		return s[1 : len(s)-1]
	}
	return s
}
