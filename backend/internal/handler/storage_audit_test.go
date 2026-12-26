// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/flaircv/flaircv/backend/internal/audit"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

// capturingAuditLogger records the events a handler emits.
type capturingAuditLogger struct{ events []audit.Event }

func (l *capturingAuditLogger) Log(_ context.Context, e audit.Event) error {
	l.events = append(l.events, e)
	return nil
}

func (l *capturingAuditLogger) Close() error { return nil }

func (l *capturingAuditLogger) find(action string) *audit.Event {
	for i := range l.events {
		if l.events[i].Action == action {
			return &l.events[i]
		}
	}
	return nil
}

func auditContext(t *testing.T) (echo.Context, uuid.UUID) {
	t.Helper()

	e := echo.New()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/storage/export", nil)
	req.Header.Set("User-Agent", "test-agent")
	return e.NewContext(req, httptest.NewRecorder()), uuid.New()
}

// Export and import are the GDPR data-portability path — export is how a data
// subject access request is answered, import is a bulk write over the same
// account — and neither left any trace at all. There was no way to answer when
// an account's data left the system or who asked for it.
//
// The event has to carry enough to be useful after the fact: who, from where,
// and what actually moved.
func TestDataPortabilityEventsCarryTheDetailsAnAuditNeeds(t *testing.T) {
	logger := &capturingAuditLogger{}
	h := &StorageHandler{auditLogger: logger}
	c, userID := auditContext(t)

	h.recordAudit(c, userID, "storage.data_exported", map[string]interface{}{
		"files_count": 3,
	})

	event := logger.find("storage.data_exported")
	if event == nil {
		t.Fatal("no audit event was recorded for an export")
	}

	if event.ActorID != userID || event.ResourceID != userID {
		t.Error("the event does not identify the user whose data moved")
	}
	if event.ActorType != "user" {
		t.Errorf("ActorType = %q, want user", event.ActorType)
	}
	if event.EventType != "storage" {
		t.Errorf("EventType = %q, want storage — this is how the category is queried", event.EventType)
	}
	if event.UserAgent != "test-agent" {
		t.Error("the request context was not captured; an audit entry with no origin " +
			"cannot answer who performed the export")
	}
	if event.CreatedAt.IsZero() {
		t.Error("the event has no timestamp")
	}
	if event.Metadata["files_count"] != 3 {
		t.Error("the event does not record what was exported")
	}
}

// A partial import must not be recorded as a complete one. The skip count is
// otherwise visible only in the free-form response message, so an audit trail
// without it would show a clean bulk write over an account where records were
// silently dropped.
func TestImportAuditRecordsSkippedRecords(t *testing.T) {
	logger := &capturingAuditLogger{}
	h := &StorageHandler{auditLogger: logger}
	c, userID := auditContext(t)

	h.recordAudit(c, userID, "storage.data_imported", map[string]interface{}{
		"experiences":   4,
		"skipped":       2,
		"skipped_items": []string{"profile", "skill: Go"},
	})

	event := logger.find("storage.data_imported")
	if event == nil {
		t.Fatal("no audit event was recorded for an import")
	}
	if event.Metadata["skipped"] != 2 {
		t.Error("the audit entry does not record that records were dropped, so a " +
			"partial import is indistinguishable from a complete one in the trail")
	}
}

// The audit logger is optional — the OSS handler may be constructed without
// one — and a missing logger must not panic the export path.
func TestAuditIsSkippedWithoutALogger(t *testing.T) {
	h := &StorageHandler{}
	c, userID := auditContext(t)

	h.recordAudit(c, userID, "storage.data_exported", nil)
}

// Both handlers must actually call it.
//
// The tests above pin the event's shape, which is the part most likely to be
// got wrong, but they exercise recordAudit directly — deleting the call from
// ExportData would leave every one of them green. Driving the real handlers
// would mean faking the whole export query surface for an assertion about one
// line, so this reads the source instead, in the same spirit as
// TestVaultEvictionHappensAfterCommit.
//
// If this fails, do not delete the call to satisfy it: export and import are
// the GDPR data-portability path and not recording them is a compliance gap.
func TestExportAndImportBothRecordAnAuditEvent(t *testing.T) {
	src, err := os.ReadFile("storage.go")
	if err != nil {
		t.Fatalf("reading storage.go: %v", err)
	}
	body := string(src)

	for _, tc := range []struct {
		handler string
		action  string
	}{
		{"func (h *StorageHandler) ExportData(", "storage.data_exported"},
		{"func (h *StorageHandler) ImportData(", "storage.data_imported"},
	} {
		start := strings.Index(body, tc.handler)
		if start < 0 {
			t.Fatalf("%s not found — was it renamed? Update this test deliberately, not reflexively.", tc.handler)
		}

		// Bound the search at the next top-level func so a call in a later
		// handler cannot satisfy this one.
		rest := body[start+len(tc.handler):]
		if next := strings.Index(rest, "\nfunc "); next >= 0 {
			rest = rest[:next]
		}

		if !strings.Contains(rest, "h.recordAudit(") || !strings.Contains(rest, tc.action) {
			t.Errorf("%s no longer records %q: the data-portability path leaves no "+
				"trace of who moved this account's data or when", tc.handler, tc.action)
		}
	}
}
