// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package service

import "context"

// finishLogin completes a password login once the credentials have been
// verified. This build issues the session immediately; there is no emailed
// confirmation step.
func (s *AuthService) finishLogin(ctx context.Context, user sessionUser) (*LoginOutcome, error) {
	session, err := s.issueSession(ctx, s.queries, user)
	if err != nil {
		return nil, err
	}

	s.auditLogin(ctx, user, nil)

	return &LoginOutcome{Session: session}, nil
}
