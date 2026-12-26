// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setRequiredEnv(t *testing.T) {
	t.Setenv("FLAIRCV_DATABASE_URL", "postgres://localhost/test")
	t.Setenv("FLAIRCV_JWT_SECRET", "test-secret-that-is-long-enough-32chars")
}

func TestFeedbackEmail_DefaultEmpty(t *testing.T) {
	setRequiredEnv(t)
	cfg, err := Load()
	require.NoError(t, err)

	assert.Empty(t, cfg.FeedbackEmail)
}

// The feedback bubble is an Enterprise Edition feature: even a configured
// recipient address must not enable it in OSS builds.
func TestFeedbackEnabled_OSSAlwaysFalse(t *testing.T) {
	setRequiredEnv(t)
	cfg := &Config{FeedbackEmail: "feedback@example.com"}

	assert.False(t, cfg.FeedbackEnabled(), "OSS builds must never report feedback as enabled")
}

func TestFeedbackEnabled_OSSEnvVarIgnored(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("FLAIRCV_FEEDBACK_EMAIL", "feedback@example.com")

	cfg, err := Load()
	require.NoError(t, err)
	assert.False(t, cfg.FeedbackEnabled())
}

func TestFeedbackEmail_JSONFileParsed(t *testing.T) {
	setRequiredEnv(t)
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	require.NoError(t, os.WriteFile(cfgPath, []byte(`{"feedback_email": "inbox@example.com"}`), 0o644))
	t.Setenv("FLAIRCV_CONFIG_FILE", cfgPath)

	cfg, err := Load()
	require.NoError(t, err)

	assert.Equal(t, "inbox@example.com", cfg.FeedbackEmail)
	assert.False(t, cfg.FeedbackEnabled(), "OSS builds stay disabled even with a recipient configured")
}
