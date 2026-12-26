// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flaircv/flaircv/backend/internal/domain"
	"github.com/flaircv/flaircv/backend/internal/pkg/token"
	"github.com/flaircv/flaircv/backend/internal/service/testutil"
)

// newTestAuthService creates an AuthService with mocks suitable for validation tests.
// The pool/queries are nil — only validation paths (before DB calls) can be tested.
func newTestAuthService(t *testing.T) *AuthService {
	t.Helper()
	tm, err := token.NewManager(strings.Repeat("x", 32), 15*time.Minute)
	require.NoError(t, err)

	return NewAuthService(
		nil, // pool — not needed for validation tests
		nil, // queries — not needed for validation tests
		nil, // rate limiter — not needed for validation tests
		tm,
		24*time.Hour,
		&testutil.MockAuditLogger{},
		&testutil.MockEmailSender{},
		"http://localhost:3000",
		false,
		nil, // ext config — not needed for validation tests
		func() int { return 12 },
	)
}

func TestAuthService_Login_Validation(t *testing.T) {
	svc := newTestAuthService(t)
	ctx := context.Background()

	tests := []struct {
		name     string
		email    string
		password string
		wantErr  error
	}{
		{
			name:     "empty email",
			email:    "",
			password: "password123",
			wantErr:  domain.ErrValidation,
		},
		{
			name:     "empty password",
			email:    "test@example.com",
			password: "",
			wantErr:  domain.ErrValidation,
		},
		{
			name:     "both empty",
			email:    "",
			password: "",
			wantErr:  domain.ErrValidation,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := svc.Login(ctx, tt.email, tt.password)
			require.Error(t, err)
			assert.True(t, errors.Is(err, tt.wantErr))
			assert.Nil(t, result)
		})
	}
}

func TestAuthService_RefreshToken_Validation(t *testing.T) {
	svc := newTestAuthService(t)
	ctx := context.Background()

	result, err := svc.RefreshToken(ctx, "")
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrValidation))
	assert.Nil(t, result)
}

func TestAuthService_Logout_Validation(t *testing.T) {
	svc := newTestAuthService(t)
	ctx := context.Background()

	err := svc.Logout(ctx, "")
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrValidation))
}
