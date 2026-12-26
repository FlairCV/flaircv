// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package config

import "os"

// ExtConfig holds additional configuration loaded via build-tagged code.
// This build has no additional fields.
type ExtConfig struct{}

// LoadExt returns an empty config in this build.
func LoadExt() *ExtConfig {
	return &ExtConfig{}
}

// UserBYOKEnabled reports whether users may configure their own AI provider
// key. Self-hosted deployments have no platform AI key, so bring-your-own-key
// is the only way to use AI features and is always on.
func (c *ExtConfig) UserBYOKEnabled() bool {
	return true
}

// UserPromptsEnabled reports whether users may view and manage their own AI
// prompt templates. Self-hosted deployments have no platform admin managing
// templates, so user prompts are on by default; set
// FLAIRCV_USER_PROMPTS_ENABLED=false to switch them off.
func (c *ExtConfig) UserPromptsEnabled() bool {
	v := os.Getenv("FLAIRCV_USER_PROMPTS_ENABLED")
	return v != "false" && v != "0"
}
