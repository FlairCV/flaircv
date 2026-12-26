// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package config

import "testing"

// Self-hosted deployments have no platform AI key, so bring-your-own-key must
// stay on regardless of the environment: switching it off would leave every
// AI feature unusable.
func TestUserBYOKEnabled_AlwaysOnInOSS(t *testing.T) {
	t.Setenv("FLAIRCV_USER_BYOK_ENABLED", "false")

	if !LoadExt().UserBYOKEnabled() {
		t.Fatal("OSS edition must always allow bring-your-own-key")
	}
}
