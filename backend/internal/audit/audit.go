// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package audit

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Event represents an auditable action in the system.
// Audit events are fire-and-forget; they must never block the user's request.
type Event struct {
	// Who performed the action.
	ActorType  string    // "user", "superadmin", "system", "worker"
	ActorID    uuid.UUID // user.id or superadmin.id (zero for system)
	ActorEmail string

	// What happened.
	EventType string // category: "auth", "profile", "accomplishment", "cv", "credit", "admin", "prompt", "storage", "ai", "job"
	Action    string // specific action: "auth.login", "cv.generated", "credit.purchased", etc.

	// On what resource.
	ResourceType string    // "user", "accomplishment", "job_application", etc.
	ResourceID   uuid.UUID // zero if not applicable

	// Context.
	IPAddress string
	UserAgent string
	RequestID uuid.UUID

	// Event-specific metadata (varies per event type).
	Metadata map[string]interface{}

	// When.
	CreatedAt time.Time
}

// Logger defines the interface for recording audit events.
// Implementation is provided by build-tagged code.
type Logger interface {
	// Log records an audit event. Implementations should be non-blocking
	// (e.g., enqueue to a job queue) to avoid slowing down user requests.
	Log(ctx context.Context, event Event) error

	// Close releases any resources held by the logger.
	Close() error
}

// Config holds configuration for the audit logger.
type Config struct {
	// AuditDatabaseURL is the connection string for the audit database.
	// Used by the build-tagged implementation when configured.
	AuditDatabaseURL string
}
