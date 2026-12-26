// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

// VaultHandler is a no-op vault handler stub.
type VaultHandler struct{}

// NewVaultHandler returns a no-op vault handler.
func NewVaultHandler(_ interface{}, _ interface{}, _ interface{}) *VaultHandler {
	return &VaultHandler{}
}

func (h *VaultHandler) UnlockVault(c echo.Context) error {
	return echo.NewHTTPError(http.StatusForbidden, "vault is not available")
}

func (h *VaultHandler) LockVault(c echo.Context) error {
	return echo.NewHTTPError(http.StatusForbidden, "vault is not available")
}

func (h *VaultHandler) GetVaultStatus(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]interface{}{
		"unlocked": false,
	})
}

func (h *VaultHandler) SetupVaultPassphrase(c echo.Context) error {
	return echo.NewHTTPError(http.StatusForbidden, "vault is not available")
}

// GetSyncStatus reports the only state an OSS install can be in: data lives in
// PostgreSQL permanently, there is nothing to sync and nothing to reconnect.
//
// It returns every field the SyncStatusResponse schema marks required. It used
// to return three of them, which typed clients would reject — a divergence the
// hand-written frontend interfaces could not catch and the generated ones did.
func (h *VaultHandler) GetSyncStatus(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]interface{}{
		"storage_provider":        "platform",
		"data_hydrated":           true,
		"needs_storage_reconnect": false,
		"has_vault_passphrase":    false,
		"has_password":            true,
		"vault_unlocked":          true,
		"indicator":               "green",
	})
}

func (h *VaultHandler) HydrateFromCloud(c echo.Context) error {
	return echo.NewHTTPError(http.StatusForbidden, "cloud hydration is not available")
}
