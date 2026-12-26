// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package service

// extraSetupHints returns no additional hints in this build.
func extraSetupHints() []setupHint {
	return nil
}
