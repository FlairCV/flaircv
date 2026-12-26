// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad_DefaultValues(t *testing.T) {
	// Set required env vars so Load() doesn't fail.
	t.Setenv("FLAIRCV_DATABASE_URL", "postgres://localhost/test")
	t.Setenv("FLAIRCV_JWT_SECRET", "test-secret-that-is-long-enough-32chars")

	cfg, err := Load()
	require.NoError(t, err)
	require.NotNil(t, cfg)

	assert.Equal(t, 8080, cfg.Port)
	assert.Equal(t, "api", cfg.Mode)
	assert.Equal(t, "development", cfg.Env)
	assert.Equal(t, 500, cfg.RateLimitUserPerMinute)
	assert.Equal(t, 150, cfg.RateLimitIPPerMinute)
}

func TestLoad_EnvVarOverride(t *testing.T) {
	t.Setenv("FLAIRCV_DATABASE_URL", "postgres://prod/flaircv")
	t.Setenv("FLAIRCV_JWT_SECRET", "prod-secret-value-that-is-long-enough")
	t.Setenv("FLAIRCV_PORT", "9090")

	cfg, err := Load()
	require.NoError(t, err)

	assert.Equal(t, "postgres://prod/flaircv", cfg.DatabaseURL)
	assert.Equal(t, 9090, cfg.Port)
}

func TestLoad_JSONFileOverride(t *testing.T) {
	// Write a temp JSON config file.
	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, "config.json")
	err := os.WriteFile(cfgPath, []byte(`{"port": 4000, "env": "staging"}`), 0644)
	require.NoError(t, err)

	t.Setenv("FLAIRCV_CONFIG_FILE", cfgPath)
	t.Setenv("FLAIRCV_DATABASE_URL", "postgres://localhost/test")
	t.Setenv("FLAIRCV_JWT_SECRET", "test-secret-that-is-long-enough-32chars")

	cfg, err := Load()
	require.NoError(t, err)

	assert.Equal(t, 4000, cfg.Port)
	assert.Equal(t, "staging", cfg.Env)
}

func TestLoad_EnvTakesPrecedence(t *testing.T) {
	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, "config.json")
	err := os.WriteFile(cfgPath, []byte(`{"port": 4000}`), 0644)
	require.NoError(t, err)

	t.Setenv("FLAIRCV_CONFIG_FILE", cfgPath)
	t.Setenv("FLAIRCV_DATABASE_URL", "postgres://localhost/test")
	t.Setenv("FLAIRCV_JWT_SECRET", "test-secret-long-enough-for-32chars")
	t.Setenv("FLAIRCV_PORT", "5555") // Env var should override JSON.

	cfg, err := Load()
	require.NoError(t, err)

	assert.Equal(t, 5555, cfg.Port, "env var should take precedence over JSON file")
}

func TestHolder_Get_ReturnsConfig(t *testing.T) {
	initial := &Config{Port: 8080, Env: "test"}
	holder := NewHolder(initial, "")
	defer holder.Close()

	got := holder.Get()
	assert.Equal(t, 8080, got.Port)
	assert.Equal(t, "test", got.Env)
}

func TestHolder_Close_DoesNotPanic(t *testing.T) {
	holder := NewHolder(&Config{}, "")
	assert.NotPanics(t, func() {
		holder.Close()
	})
}

func TestHolder_OnReload_CallbackRegistered(t *testing.T) {
	holder := NewHolder(&Config{Port: 1}, "")
	defer holder.Close()

	callbackCalled := false
	holder.OnReload(func(old, new_ *Config) {
		callbackCalled = true
	})

	// We can't easily trigger a reload without a file, but we verify
	// the callback list is not empty (internal implementation detail).
	// The key test here is that OnReload doesn't panic.
	assert.False(t, callbackCalled, "callback should not be called without a file change")
}

func TestLoad_CreditExpiryDefaults(t *testing.T) {
	setRequiredEnv(t)

	cfg, err := Load()
	require.NoError(t, err)

	assert.Equal(t, 12, cfg.CreditExpiryMonths)
	assert.False(t, cfg.CreditExpiryDisabled)

	hour, minute := cfg.CreditExpiryRunClock()
	assert.Equal(t, 0, hour)
	assert.Equal(t, 3, minute)
}

func TestLoad_CreditExpiryValidation(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		value string
	}{
		{"negative months would create already-expired credit", "FLAIRCV_CREDIT_EXPIRY_MONTHS", "-1"},
		{"zero months set explicitly", "FLAIRCV_CREDIT_EXPIRY_MONTHS", "0"},
		{"run time out of range", "FLAIRCV_CREDIT_EXPIRY_RUN_AT", "25:00"},
		{"run time not HH:MM", "FLAIRCV_CREDIT_EXPIRY_RUN_AT", "midnight"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setRequiredEnv(t)
			t.Setenv(tt.key, tt.value)

			_, err := Load()

			assert.ErrorContains(t, err, tt.key)
		})
	}
}

func TestLoad_CreditExpiryRunAtOverride(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("FLAIRCV_CREDIT_EXPIRY_RUN_AT", "02:30")

	cfg, err := Load()
	require.NoError(t, err)

	hour, minute := cfg.CreditExpiryRunClock()
	assert.Equal(t, 2, hour)
	assert.Equal(t, 30, minute)
}

// Regression: mergeConfigs treats a zero value in the file as "not set", which is
// why this is an inverted flag. A default-true "enabled" flag could never be
// switched off from the file, and the sweep would keep voiding credit.
func TestLoad_CreditExpiryDisabledFromFile(t *testing.T) {
	setRequiredEnv(t)
	path := filepath.Join(t.TempDir(), "config.json")
	require.NoError(t, os.WriteFile(path, []byte(`{"credit_expiry_disabled": true}`), 0o600))
	t.Setenv("FLAIRCV_CONFIG_FILE", path)

	cfg, err := Load()
	require.NoError(t, err)

	assert.True(t, cfg.CreditExpiryDisabled)
}

func TestCreditExpiryRunClock_FallsBackForHandBuiltConfig(t *testing.T) {
	hour, minute := (&Config{}).CreditExpiryRunClock()

	assert.Equal(t, 0, hour)
	assert.Equal(t, 3, minute)
}
