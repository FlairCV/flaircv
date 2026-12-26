// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package domain

import "errors"

// Sentinel errors for domain-level error handling.
// Services return these; the centralized error responder in the handler layer
// maps them to HTTP status codes.
var (
	// ErrNotFound indicates the requested resource does not exist (404).
	ErrNotFound = errors.New("resource not found")

	// ErrDuplicate indicates a unique constraint violation (409).
	ErrDuplicate = errors.New("resource already exists")

	// ErrForbidden indicates the user lacks permission for this action (403).
	ErrForbidden = errors.New("access denied")

	// ErrValidation indicates invalid input data (400).
	ErrValidation = errors.New("validation error")

	// ErrConflict indicates a state conflict (409).
	ErrConflict = errors.New("conflict")

	// ErrUnauthorized indicates missing or invalid authentication (401).
	ErrUnauthorized = errors.New("unauthorized")

	// ErrInsufficientCredits indicates the user lacks credits for this operation (402).
	ErrInsufficientCredits = errors.New("insufficient credits")

	// ErrNotAvailable indicates the feature is not available in this edition.
	ErrNotAvailable = errors.New("feature not available in this edition")

	// ErrRateLimited indicates the request was rate limited (429).
	ErrRateLimited = errors.New("rate limit exceeded")

	// ErrEmailNotVerified indicates the user has not verified their email (403).
	ErrEmailNotVerified = errors.New("email not verified")

	// ErrInternal indicates an internal server error (500).
	ErrInternal = errors.New("internal error")
)
