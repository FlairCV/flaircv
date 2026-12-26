// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package storage

import "log/slog"

// NewProvider creates the OSS storage provider (local filesystem only).
func NewProvider(cfg Config) StorageProvider {
	provider, err := NewLocalProvider(cfg.LocalBasePath)
	if err != nil {
		slog.Error("failed to initialize local storage, using fallback",
			slog.String("error", err.Error()),
			slog.String("base_path", cfg.LocalBasePath),
		)
		// Return a provider that will error on operations but won't crash startup.
		return &failsafeProvider{err: err}
	}

	slog.Info("storage initialized", slog.String("provider", "local"), slog.String("base_path", cfg.LocalBasePath))
	return provider
}
