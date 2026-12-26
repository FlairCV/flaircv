// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package config

import "testing"

// Self-hosted deployments have no platform admin managing prompt templates,
// so user prompts are on by default and can only be switched off explicitly.
func TestUserPromptsEnabled_OSSDefaultsOn(t *testing.T) {
	t.Setenv("FLAIRCV_USER_PROMPTS_ENABLED", "")

	if !LoadExt().UserPromptsEnabled() {
		t.Fatal("OSS edition must enable user prompts by default")
	}
}

func TestUserPromptsEnabled_OSSExplicitOff(t *testing.T) {
	for _, v := range []string{"false", "0"} {
		t.Run(v, func(t *testing.T) {
			t.Setenv("FLAIRCV_USER_PROMPTS_ENABLED", v)

			if LoadExt().UserPromptsEnabled() {
				t.Fatalf("FLAIRCV_USER_PROMPTS_ENABLED=%q: expected prompts disabled", v)
			}
		})
	}
}
