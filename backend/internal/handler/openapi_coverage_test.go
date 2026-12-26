// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package handler

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Every vault and cloud-sync endpoint must be described in api/openapi.yaml.
//
// They were not, for a long time, and the cost was not abstract: `indicator` and
// `needs_storage_reconnect` — the two fields the sync badge reads, and the ones
// that decide whether a user is told their orphaned backup is "Synced" — were
// typed by hand in two frontend files, with nothing checking either against what
// the server actually returns. Adding them to the spec immediately surfaced an
// OSS stub returning three of the seven required fields.
//
// Routes outside the spec are also outside the generated router, so they had to
// be registered by hand in main.go: two sources of routing truth that could
// disagree silently.
func TestVaultAndSyncEndpointsAreInTheOpenAPISpec(t *testing.T) {
	path := filepath.Join("..", "..", "..", "api", "openapi.yaml")
	spec, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}
	body := string(spec)

	for _, route := range []string{
		"/api/v1/vault/unlock",
		"/api/v1/vault/lock",
		"/api/v1/vault/status",
		"/api/v1/vault/setup-passphrase",
		"/api/v1/storage/hydrate",
		"/api/v1/storage/sync-status",
	} {
		if !strings.Contains(body, "\n  "+route+":") {
			t.Errorf("%s is missing from api/openapi.yaml: it gets no schema validation, "+
				"no generated client types, and must be routed by hand", route)
		}
	}
}

// The sync-status response is what the badge is derived from, so the schema has
// to carry every field the handler returns. A field the server sends but the
// spec omits is a field the generated client cannot see — which is how these
// came to be hand-typed in the first place.
func TestSyncStatusSchemaCoversEveryFieldTheHandlerReturns(t *testing.T) {
	specPath := filepath.Join("..", "..", "..", "api", "openapi.yaml")
	spec, err := os.ReadFile(specPath)
	if err != nil {
		t.Fatalf("reading spec: %v", err)
	}

	// Isolate the SyncStatusResponse schema block.
	start := strings.Index(string(spec), "    SyncStatusResponse:")
	if start < 0 {
		t.Fatal("SyncStatusResponse schema not found in api/openapi.yaml")
	}
	rest := string(spec)[start+len("    SyncStatusResponse:"):]
	if next := regexp.MustCompile(`(?m)^    \w+:`).FindStringIndex(rest); next != nil {
		rest = rest[:next[0]]
	}

	// The keys GetSyncStatus writes into its response map.
	for _, field := range []string{
		"storage_provider", "data_hydrated", "needs_storage_reconnect",
		"has_vault_passphrase", "has_password", "vault_unlocked", "indicator",
		"data_dirty_at", "last_synced_at", "last_active_at",
	} {
		if !strings.Contains(rest, field+":") {
			t.Errorf("SyncStatusResponse does not document %q, so no generated client "+
				"can read it", field)
		}
	}
}

// The import response carries a skip count. C4 could only put it in the prose
// `message` because the generated schema had nowhere for it; D6 added the
// fields, and the UI should never have to parse English to know that records
// were dropped.
func TestImportResponseSchemaCarriesTheSkipCount(t *testing.T) {
	specPath := filepath.Join("..", "..", "..", "api", "openapi.yaml")
	spec, err := os.ReadFile(specPath)
	if err != nil {
		t.Fatalf("reading spec: %v", err)
	}

	start := strings.Index(string(spec), "    ImportDataResponse:")
	if start < 0 {
		t.Fatal("ImportDataResponse schema not found")
	}
	rest := string(spec)[start:]
	if next := regexp.MustCompile(`(?m)^    \w+:`).FindStringIndex(rest[len("    ImportDataResponse:"):]); next != nil {
		rest = rest[:next[0]+len("    ImportDataResponse:")]
	}

	for _, field := range []string{"skipped:", "skipped_items:"} {
		if !strings.Contains(rest, field) {
			t.Errorf("ImportDataResponse is missing %q — a partial import is reported "+
				"only in the free-form message, so the UI cannot render it", field)
		}
	}
}
