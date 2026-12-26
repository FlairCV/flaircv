// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package service

import "context"

// RecaptchaService is a no-op in this build.
type RecaptchaService struct{}

// NewRecaptchaService returns a no-op reCAPTCHA service.
func NewRecaptchaService() *RecaptchaService {
	return &RecaptchaService{}
}

// Enabled always returns false.
func (s *RecaptchaService) Enabled() bool { return false }

// SiteKey always returns an empty string.
func (s *RecaptchaService) SiteKey() string { return "" }

// Verify always returns nil (no-op).
func (s *RecaptchaService) Verify(_ context.Context, _ *string) error { return nil }
