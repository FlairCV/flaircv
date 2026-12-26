// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package config

// FeedbackEnabled reports whether the user feedback feature is available on
// this deployment. The feedback bubble and its email delivery are Enterprise
// Edition features, so this is always false in OSS builds.
func (c *Config) FeedbackEnabled() bool {
	return false
}
