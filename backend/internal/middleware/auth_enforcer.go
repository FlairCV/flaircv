// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package middleware

// publicPaths is the set of paths that do not require authentication.
// All other paths under /api/ require a valid Bearer token.
var publicPaths = map[string]bool{
	"/healthz":                                 true,
	"/readyz":                                  true,
	"/api/v1/auth/config":                      true,
	"/api/v1/auth/register":                    true,
	"/api/v1/auth/login":                       true,
	"/api/v1/auth/login/verify-code":           true,
	"/api/v1/auth/login/resend-code":           true,
	"/api/v1/auth/refresh":                     true,
	"/api/v1/auth/forgot-password":             true,
	"/api/v1/auth/reset-password":              true,
	"/api/v1/auth/verify-email":                true,
	"/api/v1/auth/oauth/:provider":             true,
	"/api/v1/auth/oauth/:provider/callback":    true,
	"/api/v1/storage/oauth/:provider/callback": true,
	"/webhooks/stripe":                         true,
}
